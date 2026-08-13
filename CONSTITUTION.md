# Constitution (summary)

This document summarizes the default governance rules encoded in `network.yaml`.
Changing those rules is a **constitution-class** change and requires a
supermajority plus a recovery-key signature.

## Authority

- Only the **policy key** may publish `acn.head` and `acn.runtime.release`.
- **Leaders** (elected per epoch) may publish intent.
- **Members** may propose, attest, review, and vote within their roles.
- Attestations never replace the signer's own verification run.

## Quorum (defaults)

| Class | Rule |
|-------|------|
| Internal | 1 distinct attestation (proposer excluded) |
| Additive | 2 distinct attestations (proposer excluded) |
| Breaking | 2 attestations + majority of active epoch members + migration |
| Constitution | Supermajority (67%) + recovery key |

## Fence

A node may participate only while bound to the same repository remote, branch,
and root commit as `network.yaml`. Divergence causes an immediate halt
(exit code 3).

## Self-improvement

Runtime upgrades follow semver. MAJOR changes require majority vote, migration,
and canary rollout. The updater kernel is constitution-governed.
