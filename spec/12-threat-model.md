# 12 — Threat model

## Assets

- Governed source tree and signed head chain
- Policy and recovery private keys
- Claim leases and epoch membership

## Adversaries

- Compromised coding agent / prompt injection
- Malicious network peer with a valid member key
- Compromised deploy host
- Supply-chain attacker shipping a fake `acn` binary

## Controls

1. Fence binds process to repo/branch/root.
2. Every control-plane message is signed; policy-only kinds enforced.
3. Attestors re-run proofs; digests compared for deterministic kinds.
4. Claims prevent concurrent overlapping writes.
5. Updater kernel verifies policy-signed releases and supports offline rollback.
6. Constitution changes require recovery key.

## Residual risk

- Majority collusion among epoch members
- Compromise of the offline recovery key
- Bugs in proof tools themselves
