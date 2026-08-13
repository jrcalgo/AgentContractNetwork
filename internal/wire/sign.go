package wire

import (
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"fmt"

	"github.com/jrcalgo/AgentContract/internal/identity"
)

// Signer signs envelope preimages.
type Signer interface {
	Sign(preimage []byte) ([]byte, error)
	PublicKey() (string, error)
}

// MemberSigner adapts identity.MemberKey.
type MemberSigner struct {
	Key *identity.MemberKey
}

func (m MemberSigner) Sign(preimage []byte) ([]byte, error) { return m.Key.Sign(preimage) }
func (m MemberSigner) PublicKey() (string, error)           { return m.Key.PublicKey() }

// PolicySigner adapts identity.PolicyKey (pub string is P-prefixed).
type PolicySigner struct {
	Key *identity.PolicyKey
}

func (p PolicySigner) Sign(preimage []byte) ([]byte, error) {
	return p.Key.Sign(preimage), nil
}
func (p PolicySigner) PublicKey() (string, error) {
	return p.Key.PublicString(), nil
}

// SignEnvelope canonicalizes the unsigned envelope and attaches sig.
func SignEnvelope(e *Envelope, s Signer) error {
	pub, err := s.PublicKey()
	if err != nil {
		return err
	}
	e.Actor.Pub = pub
	m, err := e.unsignedMap()
	if err != nil {
		return err
	}
	can, err := Canonical(m)
	if err != nil {
		return err
	}
	pre := identity.SignPreimage(e.Kind, e.Network, can)
	sig, err := s.Sign(pre)
	if err != nil {
		return err
	}
	e.Sig = base64.RawURLEncoding.EncodeToString(sig)
	return nil
}

// VerifyEnvelope verifies the envelope signature.
// mode: "member" uses NKey verify; "policy" uses Ed25519 with P-prefixed key.
func VerifyEnvelope(e *Envelope, mode string) error {
	if e.V != EnvelopeVersion {
		return fmt.Errorf("E_ENVELOPE_VERSION")
	}
	if e.Sig == "" {
		return fmt.Errorf("E_SIGNATURE")
	}
	m, err := e.unsignedMap()
	if err != nil {
		return err
	}
	can, err := Canonical(m)
	if err != nil {
		return err
	}
	pre := identity.SignPreimage(e.Kind, e.Network, can)
	sig, err := base64.RawURLEncoding.DecodeString(e.Sig)
	if err != nil {
		return fmt.Errorf("E_SIGNATURE")
	}
	switch mode {
	case "policy":
		pub, err := identity.ParsePolicyPublic(e.Actor.Pub)
		if err != nil {
			return fmt.Errorf("E_SIGNATURE")
		}
		if !ed25519.Verify(pub, pre, sig) {
			return fmt.Errorf("E_SIGNATURE")
		}
	default:
		if err := identity.VerifyMemberSig(e.Actor.Pub, pre, sig); err != nil {
			return fmt.Errorf("E_SIGNATURE")
		}
	}
	return nil
}

// MarshalEnvelope returns JSON bytes for publishing.
func MarshalEnvelope(e *Envelope) ([]byte, error) {
	return json.Marshal(e)
}

// UnmarshalEnvelope parses an envelope from JSON.
func UnmarshalEnvelope(data []byte) (*Envelope, error) {
	var e Envelope
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, err
	}
	return &e, nil
}
