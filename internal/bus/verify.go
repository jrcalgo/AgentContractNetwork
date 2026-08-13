package bus

import (
	"fmt"

	"github.com/jrcalgo/AgentContract/internal/wire"
)

// InboundContext carries validation context for inbound messages.
type InboundContext struct {
	NetworkID      string
	EpochMembers   map[string]bool // pub -> member
	PolicyPub      string
	AllowDevActors bool
}

// ValidateInbound runs the inbound validation pipeline (steps 1-11 minus body decode).
func ValidateInbound(data []byte, ic InboundContext) (*wire.Envelope, error) {
	if len(data) > wire.MaxBodyBytes*2 {
		return nil, fmt.Errorf("E_ENVELOPE_VERSION") // size
	}
	env, err := wire.UnmarshalEnvelope(data)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}
	if env.V != wire.EnvelopeVersion {
		return nil, fmt.Errorf("E_ENVELOPE_VERSION")
	}
	if env.Network != ic.NetworkID {
		return nil, fmt.Errorf("E_NETWORK_MISMATCH")
	}
	if !wire.RegisteredKinds[env.Kind] {
		return nil, fmt.Errorf("E_UNKNOWN_KIND")
	}
	if env.Actor.Pub == "" {
		return nil, fmt.Errorf("E_SIGNATURE")
	}
	mode := "member"
	if wire.PolicyOnlyKinds[env.Kind] {
		mode = "policy"
		if ic.PolicyPub != "" && env.Actor.Pub != ic.PolicyPub {
			return nil, fmt.Errorf("E_UNAUTHORIZED_KIND")
		}
	}
	if err := wire.VerifyEnvelope(env, mode); err != nil {
		return nil, err
	}
	if env.Actor.Dev && !ic.AllowDevActors {
		return nil, fmt.Errorf("E_DEV_ACTOR")
	}
	if ic.EpochMembers != nil && !wire.PolicyOnlyKinds[env.Kind] {
		if !ic.EpochMembers[env.Actor.Pub] {
			return nil, fmt.Errorf("E_NOT_MEMBER")
		}
	}
	return env, nil
}
