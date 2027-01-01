# ADR-0008: Explicit Lease Lifecycle and Expiry Semantics

- Status: Accepted
- Date: 2026-12-12

## Context

A lease is an authority lifecycle, not merely an expiry timestamp. Requests may be pending, admitted, active, expired, revoked or failed. Invalid transitions can accidentally preserve authority. The current package models these states and evaluates expiry against a supplied time value.

## Decision

Use named states and an explicit transition table.

- Pending may become admitted or failed.
- Admitted may become active, expired, revoked or failed.
- Active may become expired, revoked or failed.
- Expired, revoked and failed are terminal in the current model.
- Check expiry before allowing a non-terminal transition; an expired lease must not become active.
- Pass the time boundary into transition methods so tests and callers control the instant being evaluated.
- Return an error for an illegal transition rather than silently rewriting state.

A lease record does not prove exclusive ownership. Distributed arbitration, durable lease recovery and resource-side fencing remain separate requirements.

## Consequences

Callers can distinguish admission from activation and terminal outcomes. The explicit transition table is more verbose than a boolean but makes authority changes auditable and testable. The current lease map is in-memory; restart loses leases, and independent daemon instances do not share a lease authority.

## Alternatives considered

- A single active boolean was rejected because it hides lifecycle and terminal states.
- Scattered implicit conditionals were rejected because they are difficult to test consistently.
- Treating expiry as sufficient fencing was rejected because a paused actor may resume after expiry.

## Evidence and revisit

Implementation: `internal/lease/lease.go`; orchestration: `internal/controlplane/coordinator.go`; tests: lease package tests. Revisit when persistence, cross-process arbitration or resource-side fencing is introduced.
