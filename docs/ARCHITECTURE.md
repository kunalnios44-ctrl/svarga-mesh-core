# Svarga Mesh Core — Architecture Notes

## 1. Scope

Svarga Mesh Core is a Go engineering project for local durability, state and control-plane foundations. Current code is a collection of local primitives and a single-process workflow. It is not a completed distributed Raft protocol.

## 2. Current component map

```text
Operator
   |
svargactl                  svargad
(local CLI)                (local HTTP daemon)
   |                         |
   |  no management API      | /healthz and /version
   |  connection yet         |
   +-----------+-------------+
               |
        [No runtime wiring
         between these yet]

In-process coordinator (library; not served by daemon)
   |                 |                 |
Policy engine    Lease lifecycle    Audit chain
   |                 |                 |
   +-----------------+-----------------+

Consensus state      State machine       Fencing guard
       |                   |                   |
       +-------------------+-------------------+
                           |
                    Local storage primitives
                       WAL / metadata
```

The diagram is a package-level view, not a claim that every component is wired into a running service. The coordinator is exercised through package tests; the daemon currently exposes only health and version endpoints.

## 3. Package responsibilities

### cmd/svargad

Owns the local HTTP server lifecycle, health/version handlers, configurable bind address, and signal-aware graceful shutdown. The default bind address is loopback. Its health response reports process endpoint availability, not cluster quorum or application readiness.

### cmd/svargactl

Provides local version, help and status output. Status explicitly reports that the control plane is not connected. There is no daemon management client yet.

### internal/wal

Append-only local record storage. Records use a length/checksum header, CRC32 integrity check, append synchronization, and incomplete-tail recovery. This is a local WAL primitive, not a replicated Raft log.

### internal/consensus

Contains Raft role/term/vote state transitions, RequestVote and AppendEntries handlers, an in-memory log, commit-index bookkeeping, and a separate metadata store. The handlers validate candidate log freshness, one-vote-per-term, leader terms, log prefixes and conflicting uncommitted suffixes. Term/vote updates are persisted through the metadata store. The log itself is not durable or replicated across network peers; election timers, heartbeats, leader orchestration, quorum-based commit, snapshots, membership changes and transport authentication remain outstanding.

### internal/statemachine

Applies explicit events to deterministic state. Future committed log entries should be applied in index order, and replay must remain deterministic.

### internal/fencing

Provides a mutex-protected monotonic epoch guard to reject stale actors within the local process. In a distributed deployment, epoch authority and persistence must be tied to the consensus-backed ownership decision; an in-memory guard alone is not a distributed lock.

### internal/lease

Models workload lease states, expiry checks, and guarded state transitions. Terminal states cannot be reactivated.

### internal/policy

Evaluates workload allowlists, SHA-256 digest format, TTL bounds, and permitted egress targets. It generates an ephemeral capability token after a successful local evaluation. This is a policy primitive, not an external identity or authorization service.

### internal/audit

Maintains an in-memory SHA-256-linked record sequence. Access is synchronized for concurrent appends and reads. The log is not persistent, externally anchored, or tamper-proof against an actor able to rewrite process memory.

### internal/controlplane

Coordinates policy evaluation, lease transitions and audit recording in-process. It is not currently exposed through an HTTP or RPC management API and is not a multi-node control plane.

## 4. Safety invariants and current limits

1. A WAL append is acknowledged only after the record has been written and synced.
2. A malformed or incomplete WAL tail must never be interpreted as a valid record.
3. A node must never move to an older consensus term.
4. A same-term transition back to follower must preserve the vote already recorded for that term.
5. State-machine application must be deterministic and ordered by committed log index when replicated log integration exists.
6. A stale fencing epoch must be rejected at the resource boundary, not merely by a caller-side check.
7. Health checks must not imply consensus quorum or application readiness unless those conditions are actually checked.

Items that depend on the future replicated protocol remain design invariants, not claims of completed functionality.

## 5. Planned runtime boundaries

- **Transport:** typed, versioned peer RPC; bounded request sizes; deadlines; authenticated peers.
- **Consensus:** election and replication protocol separated from transport and storage interfaces.
- **Storage:** WAL interface, metadata store, crash recovery, snapshots, and compaction.
- **State machine:** deterministic command validation and application.
- **Operations:** health/readiness semantics, structured logs, metrics, tracing, and configuration validation.
- **Security:** peer identity, authorization, key rotation, and strict network exposure defaults.

## 6. Delivery sequence

| Stage | Deliverable | Exit evidence |
|---|---|---|
| 1 | Local durability and state primitives | Unit tests, corruption and restart tests |
| 2 | Consensus protocol types and validation | Table-driven protocol tests |
| 3 | Election and heartbeat loop | Deterministic clock tests and multi-node tests |
| 4 | Replicated log and quorum commit | Partition and leader-change tests |
| 5 | State-machine integration | Replay and crash-recovery integration tests |
| 6 | Snapshots and membership changes | Restore, compaction, and reconfiguration tests |
| 7 | Secure operations | Authenticated peer tests, metrics, deployment and threat model |

## 7. Production-readiness boundary

Do not deploy this project as a production consensus database or use it as the sole authority for critical writes until replication, quorum safety, persistent vote/term integration, snapshot recovery, authenticated transport, resource-side fencing, and multi-node fault testing are implemented and independently reviewed.
