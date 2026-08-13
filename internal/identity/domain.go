package identity

import (
	"crypto/sha512"
)

// SignPreimage builds the domain-separated preimage for signatures:
//
//	"acn.v1:" || kind || ":" || network_id || ":" || canonical_json
func SignPreimage(kind, networkID string, canonicalJSON []byte) []byte {
	h := sha512.New()
	_, _ = h.Write([]byte("acn.v1:"))
	_, _ = h.Write([]byte(kind))
	_, _ = h.Write([]byte(":"))
	_, _ = h.Write([]byte(networkID))
	_, _ = h.Write([]byte(":"))
	_, _ = h.Write(canonicalJSON)
	return h.Sum(nil)
}
