# Working on AgentContract

You are contributing to the Autonomous Programming Network runtime (`acn`).

## Rules

1. Do not call hosted LLM APIs from this repository. Delegate generative coding to CLI adapters.
2. Do not rewrite `externals/ciac-compiler` or `externals/agent-memory-mesh`; consume them as CLIs/hosts.
3. Preserve invariants I1–I16 (fence, signatures, policy-only heads, independent proofs, claim leases).
4. Governed paths (`network.yaml`, `roles/**`, `internal/wire/**`, `internal/policy/**`, `internal/updater/kernel.go`, `internal/fence/**`, `CONSTITUTION.md`) require constitution-class process.
5. Prefer small, tested changes. Run `make test` and `make build`.

## Layout

- `cmd/` — CLI surface
- `internal/` — runtime packages
- `roles/` — role bundles
- `docs/` — operator docs
- `examples/notes/` — worked application
- `spec/` — protocol specs

## Local loop

```sh
make test
make build
./bin/acn doctor
./bin/acn sim --scenario additive_two_agents
```
