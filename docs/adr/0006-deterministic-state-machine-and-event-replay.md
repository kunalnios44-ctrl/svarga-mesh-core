# ADR-0006: Deterministic State Transitions and Event Replay

- Status: Accepted
- Date: 2026-12-12

## Context

A state machine is reproducible when the same initial state and ordered event sequence produce the same result. Hidden clocks, randomness, network calls or side effects inside transition logic make replay diverge from live execution. The current FSM models a deliberately small stopped/running lifecycle.

## Decision

Keep state transitions explicit and event-driven.

- Define the legal transition for each state/event pair.
- Reject invalid transitions without mutating the current state.
- Route replay through the same `Apply` transition function used by normal execution.
- Keep time, I/O, randomness and external side effects outside the transition function; pass any required input as explicit event data in a future extension.
- Preserve event order. Replay must not reorder or silently skip events.

The current FSM is a local in-memory lifecycle model. It is not currently driven by committed Raft entries, and the repository does not claim replicated state-machine application.

## Consequences

The small transition surface is easy to test, and invalid sequences fail at the point of application. Future event types will need explicit compatibility/versioning rules. This ADR does not supply an event store, snapshots, schema migration or exactly-once side-effect delivery.

## Alternatives considered

- Mutating state from unrelated call sites was rejected because replay could diverge from live behavior.
- Embedding external effects in transition code was rejected because it undermines determinism.
- Treating local replay as replicated application was rejected because consensus commit integration is not present.

## Evidence and revisit

Implementation: `internal/statemachine/fsm.go`; tests: `internal/statemachine/fsm_test.go`. Revisit when durable log entries are applied to the FSM or snapshots and event-version migration are designed.
