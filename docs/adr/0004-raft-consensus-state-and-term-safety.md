# ADR-0004: Raft Consensus State and Term Safety

- Status: Accepted
- Date: 2026-12-12

## Context

Raft relies on monotonically increasing terms and careful handling of role and vote state. Even before network elections and replication are implemented, local state transitions must not allow a node to move backwards in term or retain a vote that is invalid for a newer term. The current `RaftNode` models local role, term and vote transitions; it is not a complete Raft implementation.

## Decision

Keep term and vote transition rules in the consensus package rather than scattering them across callers. A newer term supersedes an older term and resets term-scoped vote state as required by the implementation. Reject or ignore stale-term input according to the method contract; never silently lower the current term.

Treat these methods as local consensus-state primitives only. Do not claim election safety, leader uniqueness, quorum commitment or log replication until the corresponding protocol and persistence are implemented.

## Consequences

The local state model is easier to test and provides a foundation for later protocol work. It does not protect state across process restart by itself, nor does it establish distributed safety without peer communication and quorum rules.

## Alternatives considered

- Letting arbitrary callers mutate fields was rejected because it bypasses transition invariants.
- Describing the package as full Raft was rejected because the required protocol paths are absent.
- Adding network behavior to this decision was deferred to a separate design with transport and failure semantics.

## Evidence and revisit

See `internal/consensus/raft_node.go` and its tests. Revisit when RequestVote, AppendEntries, election timers and replicated commit/application behavior are added.
