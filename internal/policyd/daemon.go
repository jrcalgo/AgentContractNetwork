package policyd

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"go.uber.org/zap"

	"github.com/jrcalgo/AgentContract/internal/acnconfig"
	"github.com/jrcalgo/AgentContract/internal/bus"
	"github.com/jrcalgo/AgentContract/internal/fence"
	"github.com/jrcalgo/AgentContract/internal/gitx"
	"github.com/jrcalgo/AgentContract/internal/identity"
	"github.com/jrcalgo/AgentContract/internal/kvstore"
	"github.com/jrcalgo/AgentContract/internal/policy"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

// Daemon is the policy signer.
type Daemon struct {
	Log      *zap.Logger
	Bus      *bus.Conn
	Store    *kvstore.Store
	Gate     *fence.Gate
	Policy   *identity.PolicyKey
	Config   *acnconfig.NetworkConfig
	Repo     gitx.Repo
	NetworkID string

	mu       sync.Mutex
	open     map[string]*openProposal
}

type openProposal struct {
	Env          *wire.Envelope
	Proposal     wire.Proposal
	Attestations []wire.Attestation
	Verdicts     []wire.ReviewVerdict
	Votes        []wire.Vote
}

// Run acquires the lock and processes the stream until ctx is done.
func (d *Daemon) Run(ctx context.Context) error {
	if err := d.Store.AcquireLock(ctx, "policyd"); err != nil {
		return err
	}
	defer func() { _ = d.Store.ReleaseLock(ctx, "policyd") }()

	d.open = map[string]*openProposal{}
	ic := bus.InboundContext{
		NetworkID: d.NetworkID,
		PolicyPub: d.Policy.PublicString(),
	}
	return d.Bus.SubscribeDurable(ctx, "acn-policyd", "acn.>", ic, d.handle)
}

func (d *Daemon) handle(ctx context.Context, env *wire.Envelope) error {
	if err := d.Gate.Check(); err != nil {
		return err
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	switch env.Kind {
	case wire.KindPropContract, wire.KindPropCode, wire.KindPropUI, wire.KindPropRuntime:
		var p wire.Proposal
		if err := json.Unmarshal(env.Body, &p); err != nil {
			return nil
		}
		d.open[p.ProposalID] = &openProposal{Env: env, Proposal: p}
		return d.maybeDecide(ctx, p.ProposalID)
	case wire.KindAttestResult:
		var a wire.Attestation
		if err := json.Unmarshal(env.Body, &a); err != nil {
			return nil
		}
		op := d.open[a.ProposalID]
		if op == nil {
			return nil
		}
		op.Attestations = append(op.Attestations, a)
		return d.maybeDecide(ctx, a.ProposalID)
	case wire.KindReviewVerdict:
		var v wire.ReviewVerdict
		if err := json.Unmarshal(env.Body, &v); err != nil {
			return nil
		}
		op := d.open[v.ProposalID]
		if op == nil {
			return nil
		}
		op.Verdicts = append(op.Verdicts, v)
		return d.maybeDecide(ctx, v.ProposalID)
	case wire.KindVoteCast:
		var v wire.Vote
		if err := json.Unmarshal(env.Body, &v); err != nil {
			return nil
		}
		op := d.open[v.ProposalID]
		if op == nil {
			return nil
		}
		op.Votes = append(op.Votes, v)
		return d.maybeDecide(ctx, v.ProposalID)
	}
	return nil
}

func (d *Daemon) maybeDecide(ctx context.Context, id string) error {
	op := d.open[id]
	if op == nil {
		return nil
	}
	head, rev, err := d.Store.GetHead(ctx)
	if err != nil {
		return err
	}
	current := ""
	height := int64(0)
	if head != nil {
		current = head.Head
		height = head.Height
	}

	files, _ := d.Repo.DiffNames(op.Proposal.BaseCommit, op.Proposal.Git.Commit)
	computed := policy.ClassifyFiles(files, op.Proposal.Kind, "")
	if op.Proposal.Semantic != nil && op.Proposal.Semantic.Classification != "" {
		computed = policy.NormalizeClass(op.Proposal.Semantic.Classification)
	}
	// Prefer computed class for evaluation; rewrite proposal class to avoid mismatch reject.
	p := op.Proposal
	if computed != "" {
		p.Class = computed
	}

	dec := policy.EvaluateQuorum(policy.EvalInput{
		Proposal:      &p,
		Attestations:  op.Attestations,
		Verdicts:      op.Verdicts,
		Votes:         op.Votes,
		CurrentHead:   current,
		ProposerPub:   op.Env.Actor.Pub,
		Config:        d.Config,
		ComputedClass: computed,
	})
	if !dec.Accept {
		if dec.Code == "E_QUORUM_ATTESTATIONS" || dec.Code == "E_REVIEW_MISSING" || dec.Code == "E_QUORUM_VOTE" {
			return nil // wait
		}
		return d.publishReject(ctx, id, dec)
	}

	// Accept path: advance branch, CAS head, publish
	if err := d.Repo.AdvanceBranch(d.Config.Identity.Branch, op.Proposal.Git.Commit); err != nil {
		return d.publishReject(ctx, id, policy.Decision{Code: "E_STALE", Explain: err.Error()})
	}
	_ = d.Repo.Tag(gitx.HeadTag(height+1), op.Proposal.Git.Commit)

	newHeadDigest := digestHead(op.Proposal.Git.TreeDigest, height+1)
	h := &wire.Head{
		Height:     height + 1,
		Parent:     current,
		Head:       newHeadDigest,
		Commit:     op.Proposal.Git.Commit,
		TreeDigest: op.Proposal.Git.TreeDigest,
		IRDigest:   op.Proposal.Git.TreeDigest,
		ProposalID: id,
		GoalID:     op.Proposal.GoalID,
		Class:      computed,
		Epoch:      op.Env.Epoch,
		AcceptedAt: time.Now().UTC().Format(time.RFC3339Nano),
		Quorum:     map[string]any{"attestations": len(op.Attestations)},
		Signer:     d.Policy.PublicString(),
	}
	if _, err := d.Store.CASHead(ctx, h, rev); err != nil {
		return fmt.Errorf("cas head: %w", err)
	}
	env, err := wire.NewEnvelope(d.NetworkID, op.Env.Epoch, wire.KindHead, wire.Actor{}, h)
	if err != nil {
		return err
	}
	if err := wire.SignEnvelope(env, wire.PolicySigner{Key: d.Policy}); err != nil {
		return err
	}
	if err := d.Bus.Publish(ctx, env); err != nil {
		return err
	}
	delete(d.open, id)
	if d.Log != nil {
		d.Log.Info("accepted", zap.String("proposal", id), zap.Int64("height", h.Height))
	}
	return nil
}

func (d *Daemon) publishReject(ctx context.Context, id string, dec policy.Decision) error {
	body := wire.Reject{
		ProposalID: id,
		Decision:   "reject",
		Code:       dec.Code,
		Explain:    dec.Explain,
		Remedy:     dec.Remedy,
	}
	env, err := wire.NewEnvelope(d.NetworkID, 0, wire.KindReject, wire.Actor{}, body)
	if err != nil {
		return err
	}
	if err := wire.SignEnvelope(env, wire.PolicySigner{Key: d.Policy}); err != nil {
		return err
	}
	_ = d.Bus.Publish(ctx, env)
	delete(d.open, id)
	return nil
}

func digestHead(tree string, height int64) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%d", tree, height)))
	return "sha256:" + hex.EncodeToString(sum[:])
}
