# Quickstart

## Prerequisites

- Go 1.22+
- `git`
- A NATS/JetStream host (`amq daemon` from agent-memory-mesh, or any NATS with JetStream)
- **Required for `acn up` / `propose` / `role`:** a coding agent CLI on `PATH` (`cursor-agent`, `claude`, `codex`, `gemini`, or `opencode`), or a configured `node.yaml` / `adapters.generic.argv` binary
- Optional: `ciac` CLI

Without a coding agent, operational commands fail with `E_NO_ADAPTER`. Use `acn sim` for an in-process demo that does not need a CLI agent.

## Build

```sh
make build
./bin/acn doctor
```

## Initialize a network

Inside a git repository with `remote.origin.url` set:

```sh
./bin/acn init --name my-network --yes
git add network.yaml roles/
git commit -m "acn: initialize network"
```

Store the recovery key offline. The policy private key lives under `~/.acn/keys/<name>/`.

## Start the mesh and daemons

```sh
# start NATS / amq on the configured host:port first
./bin/acn up --no-amq
```

## Demo without coding agents

```sh
./bin/acn sim --scenario additive_two_agents --json
```

This boots an embedded NATS, two scripted agents, and policyd. A proposal is attested and accepted with no human in the merge path.

## Coding agent model and live view

Governed default in `network.yaml`:

```yaml
adapters:
  preference: [cursor, claude, codex]
  models:
    claude: claude-sonnet-4-20250514
```

Per-machine override in `~/.acn/node.yaml`:

```yaml
node:
  agent_output: attached   # or quiet
adapters:
  claude:
    bin: claude
    args: ["-p"]
    model: claude-opus-4-20250514
  cursor:
    bin: cursor-agent
    # --trust required: ACN worktrees are headless; without it cursor-agent
    # blocks on Workspace Trust and exits without doing work.
    args: ["--print", "--trust"]
    model: cursor-grok-4.5
```

Precedence: `--model` flag > node.yaml > network.yaml > CLI default.

```sh
./bin/acn adapter show --json
./bin/acn role run --role backend --attach   # waiting screen + live session (display-only)
./bin/acn propose --role backend --model claude-sonnet-4-20250514 --attach
```

`acn up` always runs role children quiet; attach from a separate terminal.

## Manual work cycle

```sh
./bin/acn intent goal --title "Add notes API" --objective "CRUD notes" --accept "tests pass"
./bin/acn propose --role backend --scope handler:notes
./bin/acn attest   # on a second machine / second member key
./bin/acn head show
```
