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

## Coding agents

A real coding-agent CLI is required for `up` / `propose` / `role` (`E_NO_ADAPTER` otherwise).

**Model precedence** (highest first):

1. `--model` on `acn role run` / `acn propose` / `acn adapter show`
2. `node.yaml` `adapters.<name>.model`
3. `network.yaml` `adapters.models.<name>`
4. CLI default (no model flag passed)

Each adapter uses `--model` by default; override with `adapters.<name>.model_flag`. `generic` has no default flag and must set one when a model is configured.

**Attach mode** (`node.agent_output: attached` or `--attach`):

- Display-only: the coding agent session is streamed to the terminal; stdin is never forwarded.
- Between cycles the role process shows a waiting screen (network, role, head, model).
- `acn up` forces `--attach=false` on spawned children (concurrent TUIs interleave). For a live view run `acn role run --role <r> --attach` in a separate terminal.
- Cursor adapter defaults include `--trust` so headless worktrees do not block on Workspace Trust. If your `node.yaml` overrides `adapters.cursor.args`, keep `--trust` (or `--yolo` / `-f`) in that list.

Inspect resolution with `acn adapter show`.

## Fence

Every writer checks the identity tuple (normalized remote, branch, root commit, network name/id). Divergence releases claims and exits with code `3`.

Development escape hatch: `ACN_DEV=1 acn … --no-fence`.

## Observability

- `acn status --json`
- `acn log`
- Historian archives the stream into `.acn/archive/` via the memory package.
