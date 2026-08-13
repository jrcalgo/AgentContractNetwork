# Positioning / threat model summary

## What this is

AgentContract (`acn`) is a **governance runtime** for multi-agent coding. It does not host LLMs. It binds:

- **git** as the source of truth,
- **CIaC** as the contract/proof substrate,
- **NATS/JetStream (amq)** as the control plane,

and requires independent re-execution of proofs before a policy-signed head advances.

## Threat model (summary)

| Threat | Mitigation |
|--------|------------|
| Wrong repo/branch | Fence on identity tuple; fail closed |
| Forged proposals | Member NKey signatures on every envelope |
| Rogue merge | Only policy Ed25519 key signs heads |
| Proposer-only tests | Attestors re-run proofs; deterministic digests compared |
| Scope stomping | KV claim leases + overlap detection |
| Constitution capture | Recovery key required for constitution class |
| Supply-chain runtime | Rebuild-and-compare; guarded updater; offline rollback |
| Mesh spoofing | `network_id` binding + signature verification |

Full detail: `spec/12-threat-model.md`.
