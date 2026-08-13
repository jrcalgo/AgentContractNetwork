package agent

import (
	"context"
	"encoding/json"

	"github.com/jrcalgo/AgentContract/internal/bus"
	"github.com/jrcalgo/AgentContract/internal/fence"
	"github.com/jrcalgo/AgentContract/internal/identity"
	"github.com/jrcalgo/AgentContract/internal/roles"
	"github.com/jrcalgo/AgentContract/internal/wire"
)

// Review publishes a review.verdict for a proposal when the role is required.
func Review(ctx context.Context, b *bus.Conn, gate *fence.Gate, member *identity.MemberKey, bundle *roles.Bundle, networkID, name string, propEnv *wire.Envelope, pass bool) (*wire.ReviewVerdict, error) {
	if err := gate.Check(); err != nil {
		return nil, err
	}
	var p wire.Proposal
	if err := json.Unmarshal(propEnv.Body, &p); err != nil {
		return nil, err
	}
	if !bundle.MatchesRequired(p.Scopes) && len(bundle.RequiredFor) > 0 {
		// not required; skip
		return nil, nil
	}
	pub, _ := member.PublicKey()
	verdict := "pass"
	if !pass {
		verdict = "fail"
	}
	rv := wire.ReviewVerdict{
		ProposalID: p.ProposalID,
		Role:       bundle.Role,
		Reviewer:   pub,
		Verdict:    verdict,
		Blocking:   bundle.CanBlock,
	}
	env, err := wire.NewEnvelope(networkID, propEnv.Epoch, wire.KindReviewVerdict, wire.Actor{Name: name, Role: bundle.Role}, rv)
	if err != nil {
		return nil, err
	}
	if err := wire.SignEnvelope(env, wire.MemberSigner{Key: member}); err != nil {
		return nil, err
	}
	if err := b.Publish(ctx, env); err != nil {
		return nil, err
	}
	return &rv, nil
}
