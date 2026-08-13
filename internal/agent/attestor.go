package agent

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jrcalgo/AgentContract/internal/bus"
	"github.com/jrcalgo/AgentContract/internal/fence"
	"github.com/jrcalgo/AgentContract/internal/gitx"
	"github.com/jrcalgo/AgentContract/internal/identity"
	"github.com/jrcalgo/AgentContract/internal/proof"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

// Attest independently re-runs proofs for a proposal and publishes attest.result.
func Attest(ctx context.Context, b *bus.Conn, gate *fence.Gate, member *identity.MemberKey, repo gitx.Repo, networkID, name, runtime, worktrees string, propEnv *wire.Envelope, kinds []string) (*wire.Attestation, error) {
	if err := gate.Check(); err != nil {
		return nil, err
	}
	var p wire.Proposal
	if err := json.Unmarshal(propEnv.Body, &p); err != nil {
		return nil, err
	}
	wt := worktrees + "/attest-" + p.ProposalID
	if err := repo.WorktreeAdd(wt, p.Git.Commit); err != nil {
		return nil, err
	}
	defer func() { _ = repo.WorktreeRemove(wt) }()

	runner := proof.Runner{Dir: wt}
	var results []wire.ProofResult
	verdict := "pass"
	var mismatches []string
	for _, k := range kinds {
		pr := runner.Run(k, "")
		results = append(results, pr)
		if pr.Status != "pass" {
			verdict = "fail"
		}
		for _, op := range p.Proofs {
			if op.Kind == k && op.Deterministic && op.Digest != "" && pr.Digest != "" && op.Digest != pr.Digest {
				mismatches = append(mismatches, fmt.Sprintf("%s digest mismatch", k))
				verdict = "fail"
			}
		}
	}
	pub, _ := member.PublicKey()
	att := wire.Attestation{
		ProposalID: p.ProposalID,
		Revision:   p.Revision,
		Attestor:   pub,
		Runtime:    runtime,
		BaseHead:   p.BaseHead,
		Verdict:    verdict,
		Proofs:     results,
		Mismatches: mismatches,
	}
	env, err := wire.NewEnvelope(networkID, propEnv.Epoch, wire.KindAttestResult, wire.Actor{Name: name, Runtime: runtime}, att)
	if err != nil {
		return nil, err
	}
	if err := wire.SignEnvelope(env, wire.MemberSigner{Key: member}); err != nil {
		return nil, err
	}
	if err := b.Publish(ctx, env); err != nil {
		return nil, err
	}
	return &att, nil
}
