package wire

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"
)

const EnvelopeVersion = 1
const MaxBodyBytes = 256 * 1024

// Actor identifies the publishing member.
type Actor struct {
	Pub     string `json:"pub"`
	Name    string `json:"name,omitempty"`
	Role    string `json:"role,omitempty"`
	Runtime string `json:"runtime,omitempty"`
	Dev     bool   `json:"dev,omitempty"`
}

// Envelope is the signed governance message wrapper.
type Envelope struct {
	V       int             `json:"v"`
	ID      string          `json:"id"`
	TS      string          `json:"ts"`
	Network string          `json:"network"`
	Epoch   int64           `json:"epoch"`
	Kind    string          `json:"kind"`
	Subject string          `json:"subject"`
	Actor   Actor           `json:"actor"`
	Body    json.RawMessage `json:"body"`
	Sig     string          `json:"sig,omitempty"`
}

// NewEnvelope constructs an unsigned envelope with a fresh id and timestamp.
func NewEnvelope(networkID string, epoch int64, kind string, actor Actor, body any) (*Envelope, error) {
	if !RegisteredKinds[kind] {
		return nil, fmt.Errorf("unregistered kind %q", kind)
	}
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	if len(raw) > MaxBodyBytes {
		return nil, fmt.Errorf("body exceeds %d bytes", MaxBodyBytes)
	}
	id, err := newID()
	if err != nil {
		return nil, err
	}
	return &Envelope{
		V:       EnvelopeVersion,
		ID:      id,
		TS:      time.Now().UTC().Format(time.RFC3339Nano),
		Network: networkID,
		Epoch:   epoch,
		Kind:    kind,
		Subject: KindToSubject(kind),
		Actor:   actor,
		Body:    raw,
	}, nil
}

func newID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func (e *Envelope) unsignedMap() (map[string]any, error) {
	bodyGeneric, err := rawToGeneric(e.Body)
	if err != nil {
		return nil, err
	}
	actor := map[string]any{"pub": e.Actor.Pub}
	if e.Actor.Name != "" {
		actor["name"] = e.Actor.Name
	}
	if e.Actor.Role != "" {
		actor["role"] = e.Actor.Role
	}
	if e.Actor.Runtime != "" {
		actor["runtime"] = e.Actor.Runtime
	}
	if e.Actor.Dev {
		actor["dev"] = true
	}
	return map[string]any{
		"v":       e.V,
		"id":      e.ID,
		"ts":      e.TS,
		"network": e.Network,
		"epoch":   json.Number(fmt.Sprintf("%d", e.Epoch)),
		"kind":    e.Kind,
		"subject": e.Subject,
		"actor":   actor,
		"body":    bodyGeneric,
	}, nil
}

func rawToGeneric(raw json.RawMessage) (any, error) {
	if len(raw) == 0 {
		return map[string]any{}, nil
	}
	var v any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}
