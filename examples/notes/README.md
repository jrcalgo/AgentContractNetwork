# Example: notes

A minimal worked application for ACN demos.

## Contract sketch

- Resource: `Note { id, title, body, created_at }`
- Operations: create, list, get, update, delete
- Proofs: unit tests + optional `ciac` check when a contract file is present

## ACN usage

1. Initialize ACN in this directory (or your app repo).
2. Publish an intent goal for "notes CRUD".
3. Let a `backend` role claim `handler:notes` and propose.
4. Attest on a second node; policyd advances the head.

See `docs/quickstart.md`.
