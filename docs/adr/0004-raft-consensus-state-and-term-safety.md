# ADR-0004: Raft Consensus State and Term Safety

- Status: Accepted
- Date: 2026-12-12

## Context

Raft relies on monotonically increasing terms and careful handling of role and vote state. Even before network elections and replication are implemented, local state transitions must not allow a node to move backwards in term or retain a vote that is invalid for a newer term. The current `RaftNode` models local role, term and vote transitions; it is not a complete Raft implementation.

## Decision

Keep term and vote transition rules in the consensus package rather than scattering them across callers. A newer term supersedes an older term and resets term-scoped vote state as required by the implementation. Reject or ignore stale-term input according to the method contract; never silently lower the current term.

Treat these methods and the current RPC handlers as local protocol primitives only. Do not claim election safety, leader uniqueness, quorum commitment or durable replicated-log safety: peer transport, election orchestration, quorum rules and log persistence are still absent.

## Consequences

The local state model and RequestVote/AppendEntries handlers are covered by package tests. Term/vote metadata is persisted through the metadata store, including file and containing-directory sync. The in-memory log is not durable, and no peer communication or quorum protocol establishes distributed safety.

## Alternatives considered

- Letting arbitrary callers mutate fields was rejected because it bypasses transition invariants.
- Describing the package as full Raft was rejected because peer transport, elections, quorum replication and durable log integration remain absent.
- Adding network behavior to this decision was deferred to a separate design with transport and failure semantics.

## Evidence and revisit

See `internal/consensus/raft_node.go`, `internal/consensus/raft_rpc.go`, `internal/consensus/meta_store.go` and their tests. Revisit when peer transport, election timers, quorum commit and durable replicated-log application are implemented.
