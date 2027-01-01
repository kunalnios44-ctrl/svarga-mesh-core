# ADR-0001: Local-First Architecture and Explicit System Boundaries

- Status: Accepted
- Date: 2026-12-12

## Context

The repository contains WAL, consensus, state-machine, fencing, lease, policy, audit, control-plane and HTTP-daemon packages. Their presence must not be mistaken for a fully distributed service. The current daemon is a single process: it wires a local coordinator and a local consensus node, while peer transport, election orchestration, quorum commitment, membership management and authenticated inter-node communication are absent.

A precise boundary is necessary because package-level capabilities, runtime integration and production guarantees are different evidence levels.

## Decision

Keep the implementation local-first and describe each capability at the level actually demonstrated:

1. **Primitive:** package code and unit tests exist.
2. **Integrated local path:** the daemon or another runtime entry point wires the primitive.
3. **Distributed guarantee:** multi-node protocol, failure handling and fault tests demonstrate the guarantee.

Do not promote a primitive or local integration into a cluster or high-availability claim. Any future distributed path must define transport, identity, timeout, persistence, consistency and recovery contracts before being described as complete.

## Consequences

The project can evolve incrementally without obscuring its limits. The daemon's HTTP API and local persisted consensus state are real integrations; they do not establish cluster availability, leader uniqueness or quorum safety. Operators must treat the service as a local engineering prototype and must not use it as the sole authority for critical distributed writes.

## Alternatives considered

- Calling the package set a complete distributed control plane was rejected: code presence is not proof of end-to-end behavior.
- Deferring all implementation until clustering exists was rejected: local durability and policy primitives can be tested independently.
- Wiring every package into a production topology immediately was rejected until the missing distributed contracts exist.

## Evidence and revisit

See `cmd/svargad/main.go`, `internal/controlplane`, `internal/consensus`, `internal/wal` and `docs/ARCHITECTURE.md`. Revisit only when multi-node transport, elections, quorum commit, replicated recovery and fault-injection tests are implemented.
