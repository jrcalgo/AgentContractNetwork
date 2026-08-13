# AgentContract

**Autonomous Programming Network (`acn`)** — governance for git + [CIaC](https://github.com/jrcalgo/ciac-compiler) + [agent-memory-mesh](https://github.com/jrcalgo/agent-memory-mesh).

`acn` turns one git repository, one CIaC contract, and one NATS/JetStream mesh into a self-governing programming network whose workers are CLI coding agents (Cursor, Claude Code, Codex, and others).

## Quick start

```sh
make build
./bin/acn doctor
./bin/acn sim --scenario additive_two_agents --json
```

Initialize a network inside a target repository:

```sh
cd /path/to/your/repo
acn init --name my-network --yes
# start NATS/amq, then:
acn up --no-amq
```

See [docs/quickstart.md](docs/quickstart.md).

## Architecture

| Plane | Substrate | Role |
|-------|-----------|------|
| Truth | git | Source, history, artifacts |
| Control | JetStream (`acn.>`) + KV | Proposals, votes, claims, signed heads |
| Proof | `ciac` + language tests | Independent verification on every node |
| Governance | this repo | Constitution, roles, policy signer |

## Commands

`init`, `join`, `up`, `down`, `status`, `doctor`, `keys`, `bundle`, `epoch`, `leader`, `intent`, `claim`, `propose`, `attest`, `review`, `vote`, `head`, `log`, `deploy`, `runtime`, `role`, `sim`

## Docs

- [Quickstart](docs/quickstart.md)
- [Operating](docs/operating.md)
- [Runbook](docs/runbook.md)
- [Positioning / threat model](docs/positioning.md)
- [CONSTITUTION.md](CONSTITUTION.md)
- [AGENTS.md](AGENTS.md)

## License

Apache-2.0
