# ADR-0008: Lease Lifecycle and State Transition Enforcement

- Status: Accepted
- Date: 2026-12-12

## Context

Lease handling is more than storing an expiry time. Requests can be pending, admitted, active, expired, revoked or failed, and invalid transitions can accidentally grant or retain authority. The current lease package represents these states explicitly and checks expiry during relevant operations.

## Decision

Model the lease lifecycle with named states and explicit transition rules. Admission and activation are separate steps; expiration and revocation must stop a lease from being treated as active. Invalid transitions return an error rather than silently rewriting state.

Use the injected or supplied time boundary consistently for expiry decisions. A lease record alone does not prove exclusive ownership: distributed arbitration and resource-side fencing are separate responsibilities.

## Consequences

Callers can distinguish a lease that was requested from one that was admitted or active. Tests can cover each legal and illegal transition. The model is more verbose than a boolean, but makes authority changes visible.

The current implementation does not provide a distributed lease service, durable lease recovery or protection against two independent processes granting the same lease.

## Alternatives considered

- A single active boolean was rejected because it hides lifecycle history and failure states.
- Implicit transitions based on scattered conditionals were rejected because they are difficult to audit.
- Treating lease expiry as sufficient fencing was rejected because a paused stale actor may resume after expiry.

## Evidence and revisit

See `internal/lease/lease.go` and its tests. Revisit when leases are persisted, arbitrated across nodes or integrated with the fencing mechanism.
