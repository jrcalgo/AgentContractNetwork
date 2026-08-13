# Quickstart

## Prerequisites

- Go 1.22+
- `git`
- A NATS/JetStream host (`amq daemon` from agent-memory-mesh, or any NATS with JetStream)
- Optional: `ciac` CLI, and a coding agent CLI (`cursor-agent`, `claude`, `codex`, …)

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

## Manual work cycle

```sh
./bin/acn intent goal --title "Add notes API" --objective "CRUD notes" --accept "tests pass"
./bin/acn propose --role backend --scope handler:notes
./bin/acn attest   # on a second machine / second member key
./bin/acn head show
```
