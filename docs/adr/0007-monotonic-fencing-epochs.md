# ADR-0007: Monotonic Fencing Epochs and Stale-Actor Protection

- Status: Accepted
- Date: 2026-12-12

## Context

A lease or ownership handoff can leave an old actor running after a newer actor has taken over. A simple boolean saying that an actor is active cannot distinguish a current owner from a delayed process holding stale authority. Fencing tokens address this by assigning increasing epochs and requiring protected operations to reject older epochs.

The current fencing implementation maintains a monotonic epoch guard in process memory.

## Decision

Represent ownership generations with monotonically increasing epochs. A protected operation must compare the supplied epoch with the current accepted epoch and reject stale values. Epoch advancement must never move backwards within the lifetime of the guard.

Document the current scope accurately: the existing guard is process-local. It does not provide globally unique epochs across restarts or multiple nodes without a durable, authoritative allocator and enforcement at the resource being protected.

## Consequences

Within its current scope, the guard can prevent an older in-process actor from being accepted after a newer epoch has been recorded. Distributed fencing remains incomplete until the protected resource itself validates tokens and the allocator survives restart and coordinates across nodes.

## Alternatives considered

- A boolean ownership flag was rejected because it cannot order successive owners.
- Wall-clock timestamps were rejected as fencing tokens because clocks can drift or move.
- Claiming distributed stale-writer protection from a process-local counter was rejected.

## Evidence and revisit

See `internal/fencing/epoch.go` and tests. Revisit when epoch allocation becomes durable and resource-side validation is implemented.
