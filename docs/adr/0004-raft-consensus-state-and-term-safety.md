# ADR-0004: Raft Term, Vote and Log-Transition Safety

- Status: Accepted
- Date: 2026-12-12

## Context

Raft safety depends on monotonic terms, at most one vote per term, log-freshness checks and refusing to overwrite committed entries. The repository implements local `RaftNode` transitions and RequestVote/AppendEntries handlers. It can optionally persist term/vote metadata and complete log snapshots through the metadata store and WAL.

The code does not implement peer transport, election timers, heartbeat orchestration, quorum calculation, leader-change orchestration or a replicated state-machine service.

## Decision

Keep protocol-state mutation inside the consensus package and enforce these local invariants:

- A node never accepts a lower term.
- A higher term resets the prior term's vote and moves the node to follower.
- A candidate persists its new term and self-vote before publishing that transition.
- A vote is granted only when the candidate log is at least as up to date and the local node has not voted for another candidate in that term.
- AppendEntries validates the previous-log prefix and rejects conflicts with committed entries.
- When storage is configured, persist the resulting log snapshot before publishing the new in-memory log and commit index.

Treat handlers as local protocol primitives. Do not infer election safety, leader uniqueness or quorum commitment from their existence.

## Consequences

State transitions and request validation can be tested deterministically. Storage-backed construction restores metadata and WAL snapshots, but the current service still lacks a peer network and a complete distributed Raft lifecycle. A single-node status response is diagnostic state, not evidence of a functioning cluster.

## Alternatives considered

- Allowing callers to mutate term, vote or log fields was rejected because it bypasses invariants.
- Calling the current implementation complete Raft was rejected because transport, elections and quorum commit are absent.
- Adding network orchestration to local transition methods was rejected because transport and failure semantics need a separate design.

## Evidence and revisit

See `internal/consensus/raft_node.go`, `raft_rpc.go`, `meta_store.go` and their tests. Revisit after authenticated peer transport, deterministic elections, quorum replication, committed-entry application and multi-node partition tests exist.
