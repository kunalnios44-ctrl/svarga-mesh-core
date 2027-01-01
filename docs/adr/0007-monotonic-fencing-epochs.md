# ADR-0007: Monotonic Fencing Epochs for Stale-Actor Rejection

- Status: Accepted
- Date: 2026-12-12

## Context

A lease expiry or ownership handoff does not stop a paused process from resuming with stale authority. A boolean owner flag cannot order successive owners. Fencing tokens use monotonically increasing epochs so a protected resource can reject an operation from an older owner.

The current guard is mutex-protected but stores its epoch only in process memory.

## Decision

Represent ownership generations as unsigned, monotonically increasing epochs.

- Advance only to a value strictly greater than the current epoch.
- Reject equal or lower values.
- Accept an operation only when its supplied epoch equals the guard's current epoch.
- Keep the check and epoch mutation synchronized within the guard.

The guard is a local primitive only. It does not allocate globally unique epochs, survive restart, coordinate multiple nodes or enforce a token at an external resource boundary.

## Consequences

Within one process lifetime, the guard can reject stale actors after a newer epoch has been recorded. Restart resets the in-memory authority unless a caller supplies a trusted initial value. Distributed fencing requires a durable authoritative allocator and validation by the actual resource performing the protected write; caller-side checks alone are insufficient.

## Alternatives considered

- A boolean active flag was rejected because it cannot distinguish old and new owners.
- Wall-clock timestamps were rejected because clocks can drift or move backwards.
- Claiming distributed stale-writer protection from an in-memory counter was rejected.

## Evidence and revisit

Implementation: `internal/fencing/epoch.go`; tests: fencing package tests. Revisit when durable allocation, consensus-backed ownership and resource-side token validation are implemented.
