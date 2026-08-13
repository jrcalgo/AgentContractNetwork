package policyd

import (
	"context"
	"fmt"
	"time"

	"github.com/jrcalgo/AgentContract/internal/gitx"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

// acceptProposal advances git, CAS head, and publishes acn.head.
func (d *Daemon) acceptProposal(ctx context.Context, op *openProposal, current string, height int64, rev uint64, class string) error {
	id := op.Proposal.ProposalID
	if err := d.Repo.AdvanceBranch(d.Config.Identity.Branch, op.Proposal.Git.Commit); err != nil {
		return d.publishReject(ctx, id, rejectDec("E_STALE", err.Error(), ""))
	}
	_ = d.Repo.Tag(gitx.HeadTag(height+1), op.Proposal.Git.Commit)
	h := &wire.Head{
		Height: height + 1, Parent: current, Head: digestHead(op.Proposal.Git.TreeDigest, height+1),
		Commit: op.Proposal.Git.Commit, TreeDigest: op.Proposal.Git.TreeDigest, IRDigest: op.Proposal.Git.TreeDigest,
		ProposalID: id, GoalID: op.Proposal.GoalID, Class: class, Epoch: op.Env.Epoch,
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
	return d.Bus.Publish(ctx, env)
}
