# ADR-0010: In-Process Control Plane Coordination

- Status: Accepted
- Date: 2026-12-12

## Context

The control plane needs a place to coordinate policy evaluation, lease handling and audit recording. The current coordinator composes these responsibilities inside one process. This keeps the initial service boundary small, but it does not create a distributed coordinator or shared state across daemon instances.

## Decision

Keep coordination in the `internal/controlplane` package and make its dependencies explicit. The coordinator is responsible for sequencing the local policy, lease and audit operations exposed by the current implementation. Do not infer cross-process serialization or cluster-wide ownership from this composition.

Callers must handle returned errors and must not assume that a partially completed sequence has been rolled back unless a transaction or compensation mechanism explicitly guarantees it.

## Consequences

The current control path is straightforward to test without introducing a message broker or remote service. The trade-off is that concurrent requests, process restart and multiple daemon instances require additional design. In particular, coordinator-level synchronization and durable transaction boundaries must be considered before relying on it for concurrent production workloads.

## Alternatives considered

- Introducing a distributed service dependency immediately was rejected as premature for the local-first scope.
- Hiding policy, lease and audit calls in global state was rejected because it obscures dependencies.
- Claiming atomic multi-step behavior without transactional support was rejected.

## Evidence and revisit

See `internal/controlplane/coordinator.go`. Revisit when concurrency guarantees, persistence boundaries or multi-instance coordination become requirements.
