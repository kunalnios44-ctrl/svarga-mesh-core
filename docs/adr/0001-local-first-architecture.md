# ADR-0001: Local-First Architecture and System Boundaries

- Status: Accepted
- Date: 2026-12-12

## Context

Svarga Mesh Core contains packages for storage, consensus state, leases, fencing, audit and control-plane coordination. Their presence can make the system appear more distributed than the current runtime actually is. The daemon exposes health and version endpoints; coordinator state is held in-process. The Raft node models role, term and vote transitions, but the current implementation does not provide peer transport, elections, quorum calculation or replicated log application.

That distinction is important. Operators must not infer cluster guarantees from package names or design intent.

## Decision

Keep the project explicitly local-first. Treat packages as independently testable building blocks, and describe a capability as implemented only when runtime wiring and tests demonstrate it. Do not describe the current repository as a production cluster or a complete Raft implementation.

Future distributed behavior must have explicit contracts between transport, consensus, storage and state-machine application, backed by multi-node tests.

## Consequences

Local primitives can be developed and verified without overstating availability or consistency. Cluster availability, quorum safety, replicated durability and distributed coordination remain out of scope until implemented. Documentation and operational claims must track executable behavior.

## Alternatives considered

- Calling the current package set a complete distributed control plane was rejected because package presence is not runtime integration.
- Removing all foundations until clustering is complete was rejected because local primitives have independent value.
- Wiring every package into the daemon immediately was deferred until service contracts and security boundaries are defined.

## Evidence and revisit

Relevant areas include `cmd/svargad`, `internal/controlplane`, `internal/consensus` and `internal/wal`. Revisit when peer communication, elections and replicated state application exist end to end.
