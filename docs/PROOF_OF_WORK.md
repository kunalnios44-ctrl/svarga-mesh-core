# Svarga Mesh Core — Proof of Work

This document is an index to inspectable source, tests, Git history and CI results. It is not a claim that the project is complete or production-ready.

## Development environment

- Development workflow: Android device using Termux.
- Go toolchain used during this work: Go 1.26.4.
- Module: `github.com/kunalnios44-ctrl/svarga-mesh-core`.
- The repository currently has no third-party Go module dependencies.

## Implementation evidence

| Area | Source and tests | Inspectable behavior |
|---|---|---|
| Disk WAL | [implementation](../internal/wal/disk_wal.go), [tests](../internal/wal/disk_wal_test.go) | Length-prefixed records, CRC32 validation, append sync, bounded record size and incomplete-tail recovery |
| Consensus state and RPC handlers | [state](../internal/consensus/raft_node.go), [RPC](../internal/consensus/raft_rpc.go), [tests](../internal/consensus/raft_rpc_test.go) | In-memory role/term/vote transitions; RequestVote freshness and one-vote checks; AppendEntries prefix/conflict handling and commit-index bookkeeping. Log replication is not durable or networked |
| Consensus metadata | [implementation](../internal/consensus/meta_store.go), [tests](../internal/consensus/meta_store_test.go) | JSON metadata saved through temporary-file replacement, file sync and containing-directory sync |
| Fencing | [implementation](../internal/fencing/epoch.go), [tests](../internal/fencing/epoch_test.go) | Mutex-protected monotonic epoch and stale-epoch rejection |
| State machine | [implementation](../internal/statemachine/fsm.go), [tests](../internal/statemachine/fsm_test.go) | Explicit transitions and deterministic event replay |
| Lease lifecycle | [implementation](../internal/lease/lease.go), [tests](../internal/lease/lease_test.go) | Admission, activation, expiry, revocation and failure transitions |
| Policy engine | [implementation](../internal/policy/engine.go), [tests](../internal/policy/engine_test.go) | Workload allowlist, SHA-256 digest format, TTL bounds, egress allowlist and ephemeral capability token |
| Audit chain | [implementation](../internal/audit/log.go), [tests](../internal/audit/log_test.go) | In-memory SHA-256-linked records, tamper detection, defensive record copies and synchronized concurrent access |
| Local coordinator | [implementation](../internal/controlplane/coordinator.go), [tests](../internal/controlplane/coordinator_test.go) | Mutex-serialized policy-to-lease workflow with audit recording; concurrent lifecycle test exercises shared coordinator access |
| Daemon | [implementation](../cmd/svargad/main.go), [tests](../cmd/svargad/main_test.go) | Local health/version HTTP handlers and graceful shutdown path |
| CLI | [implementation](../cmd/svargactl/main.go), [tests](../cmd/svargactl/main_test.go) | Version/help/status output and unknown-command exit code |
| Architecture | [notes](ARCHITECTURE.md), [diagram](../assets/svarga-mesh-architecture.svg) | Package boundaries, design invariants and explicit limitations |

## CI verification

Workflow definition: [`.github/workflows/ci.yml`](../.github/workflows/ci.yml).

Latest verified run:

- [Run #48937299441 — commit `2df4b50`](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/runs/48937299441)
- Result: **success** (completed on 2026-12-12)
- Functional job: `go test -count=1 ./...` and `go test -race -count=1 ./...` — success.
- Static job: tracked-Go-file `gofmt` check and `go vet ./...` — success.
- Reliability job: `go build ./...`, test-suite execution/RAM measurement and resource-report upload — success.

This evidence applies to the linked commit only. A new workflow run must pass after any later source or workflow change before that later revision can be described as CI-verified.

## Reproduce checks locally

Run from the repository root with Go 1.26.4:

```sh
gofmt -w $(find . -name '*.go' -type f)
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
go build ./...
```

## AI assistance disclosure

AI assistance was used during parts of planning, code review, debugging and documentation. This is disclosed rather than hidden. Source files, tests, commits and CI logs are the inspectable evidence; AI-assisted prose is not a substitute for implementation evidence.

This disclosure does not imply that AI independently executed commands on the development device or verified results that are not visible in the repository.

## Current limitations

This repository is an early implementation of distributed-systems foundations. It is **not** a completed Raft implementation and is **not production-ready**.

Peer-to-peer network transport and replication, election timers and heartbeat orchestration, leader changes, quorum-based commit, durable replicated-log recovery, snapshots, membership changes, authenticated peer transport, and multi-node fault testing remain future work. RequestVote and AppendEntries handlers exist, but they are not a complete networked Raft cluster. The audit chain is in-memory; the coordinator is a local in-process workflow; daemon health is not cluster health; CLI status does not query a running daemon; and the fencing guard is not a distributed lock.

## Contact

Project contact: [kunalnios44@gmail.com](mailto:kunalnios44@gmail.com)

Repository: https://github.com/kunalnios44-ctrl/svarga-mesh-core
