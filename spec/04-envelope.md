# 04 — Envelope

Every control-plane message is a versioned envelope:

- `v`, `id`, `ts`, `network`, `epoch`, `kind`, `subject`, `actor`, `body`, `sig`
- Signature covers canonical JSON of the unsigned fields (RFC 8785-style)
- Domain-separated preimage: `acn.sig.v1 | kind | network | canonical`
- Member kinds: NKey; policy-only kinds: Ed25519 (`P…` pubkey)
