# ADR-0006: Deterministic State Machine and Event Replay

- Status: Accepted
- Date: 2026-12-12

## Context

A state machine is easier to reason about when the same ordered inputs produce the same resulting state. The current FSM models a small lifecycle with stopped and running states and applies start/stop events. Replay can rebuild that lifecycle by applying the same event sequence.

## Decision

Keep state transitions explicit and event-driven. Validate whether an event is legal for the current state before applying it, and make replay use the same transition path as live application. Avoid hidden time, random values, network calls or other external inputs inside transition logic.

The current FSM is a local lifecycle model. It is not yet a replicated state machine driven by a committed Raft log.

## Consequences

Tests can exercise transitions and replay deterministically. Invalid transitions can be reported at the boundary rather than silently producing ambiguous state. The trade-off is that richer workflows need explicit event definitions and versioning rules.

Replay correctness depends on preserving event order and compatible event interpretation. Snapshotting and event-schema migration are not addressed here.

## Alternatives considered

- Mutating state from unrelated call sites was rejected because it makes replay behavior diverge from live behavior.
- Embedding external side effects in transition functions was rejected because it prevents deterministic replay.
- Claiming replicated application was rejected until consensus commit integration exists.

## Evidence and revisit

See `internal/statemachine/fsm.go` and its tests. Revisit when the FSM consumes durable log entries or requires snapshots and event-version migration.
