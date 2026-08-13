# Runbook

## Fence halt (exit 3)

1. Read stderr JSON halt event.
2. Confirm remote/branch/root_commit against `network.yaml`.
3. Fix checkout (`git fetch`, checkout governed branch, ensure not shallow).
4. Restart with `acn up`.

## Quorum stuck

- `E_QUORUM_ATTESTATIONS`: wait for independent attestors; check heartbeats.
- `E_REVIEW_BLOCKED`: address blocking role findings.
- `E_STALE`: rebase proposal onto current head.
- `E_CLASS_MISMATCH`: re-open with computed class.

## Policyd lock held

Only one policyd may hold `acn_locks/policyd`. Stop the other signer or wait for TTL expiry.

## Deploy rollback

Automatic when health budgets fail. Manual: inspect `acn.deploy.rollback` events; previous signed head is re-applied. Attempt caps and cooldowns are in `network.yaml`.

## Runtime rollback (offline)

```sh
acn runtime rollback
```

No network access required; flips `~/.acn/runtime/current` to `previous`.

## Policy key rotation

1. `acn down` on signer host.
2. Ceremony with recovery key (offline).
3. Update `identity.policy_pubkey` via constitution-class proposal.
4. Re-pin keys under `~/.acn/pins/`.
