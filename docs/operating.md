# Operating guide

## Planes

| Plane | Substrate | Writers |
|-------|-----------|---------|
| Truth | git (`refs/acn/…`, governed branch) | agents (proposals), policyd (advance) |
| Control | JetStream `acn.>` + KV | all signed members |
| Proof | `ciac` + language tools | every attestor independently |
| Governance | `network.yaml`, roles, constitution | recovery/policy ceremonies |

## Day-2 operations

- **Epochs:** `acn epoch open` (policy signer) after members heartbeat.
- **Leaders:** `acn leader show` — deterministic election from epoch members.
- **Intent:** leaders publish `acn intent goal`; agents refuse work without a live goal.
- **Claims:** KV leases with TTL; overlapping scopes are rejected (`E_CLAIM_CONFLICT`).
- **Heads:** only the policy key signs `acn.head`; CAS in `acn_head` KV.
- **Deploy:** enable `deploy.enabled` and run `acn up --deployd`.
- **Runtime:** `acn runtime release` then `acn runtime install`; rollback is offline.

## Fence

Every writer checks the identity tuple (normalized remote, branch, root commit, network name/id). Divergence releases claims and exits with code `3`.

Development escape hatch: `ACN_DEV=1 acn … --no-fence`.

## Observability

- `acn status --json`
- `acn log`
- Historian archives the stream into `.acn/archive/` via the memory package.
