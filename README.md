# Svarga Mesh Core

**Go · Distributed Systems Foundations · Platform Engineering**

[![CI](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.26.4-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Dependencies](https://img.shields.io/badge/Go%20dependencies-standard%20library-5B8C5A)](go.mod)

Svarga Mesh Core is an independent Go engineering project exploring local durability, state management, policy evaluation and control-plane building blocks. It is designed as an inspectable codebase: implementation, tests, architecture notes, commit history and CI results are linked so reviewers can evaluate what exists rather than rely on broad claims.

> **Scope:** this repository is not a complete distributed control plane, production consensus database or production-ready Raft implementation. Peer replication, quorum-based commits and a networked cluster are not implemented.

<p align="center">
  <img src="./assets/svarga-mesh-banner.svg" width="100%" alt="Svarga Mesh Core engineering banner">
</p>

<p align="center">
  <a href="docs/ARCHITECTURE.md">Architecture</a> ·
  <a href="docs/PROOF_OF_WORK.md">Implementation evidence</a> ·
  <a href="docs/VERIFICATION_LOG.md">Verification log</a> ·
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions">CI history</a> ·
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main">Commit history</a>
</p>

## Engineering focus

The project focuses on several areas relevant to Go backend, platform and distributed-systems engineering:

| Area | Implemented behaviour | Evidence |
|---|---|---|
| Local durability | Append-only disk WAL, length-prefixed records, CRC32 validation, append sync and incomplete-tail recovery | [WAL source](internal/wal/disk_wal.go) · [WAL tests](internal/wal/disk_wal_test.go) |
| Consensus foundations | Raft state transitions, RequestVote and AppendEntries handlers, in-memory log-prefix/conflict checks and commit-index bookkeeping | [Consensus source](internal/consensus/raft_node.go) · [RPC](internal/consensus/raft_rpc.go) · [Tests](internal/consensus/raft_rpc_test.go) |
| Persistent metadata | JSON metadata storage using temporary-file replacement, file sync and directory sync | [Metadata source](internal/consensus/meta_store.go) · [Tests](internal/consensus/meta_store_test.go) |
| State machine | Explicit state transitions and deterministic event replay | [Source](internal/statemachine/fsm.go) · [Tests](internal/statemachine/fsm_test.go) |
| Fencing | Mutex-protected monotonic epoch checks within one process | [Source](internal/fencing/epoch.go) · [Tests](internal/fencing/epoch_test.go) |
| Lease lifecycle | Admission, activation, expiry, revocation and failure transitions | [Source](internal/lease/lease.go) · [Tests](internal/lease/lease_test.go) |
| Policy evaluation | Workload allowlists, digest-format checks, TTL bounds, egress allowlists and ephemeral local capability tokens | [Source](internal/policy/engine.go) · [Tests](internal/policy/engine_test.go) |
| Audit records | In-memory SHA-256-linked records, integrity verification and synchronized access | [Source](internal/audit/log.go) · [Tests](internal/audit/log_test.go) |
| Local coordination | In-process policy, lease and audit workflow | [Source](internal/controlplane/coordinator.go) · [Tests](internal/controlplane/coordinator_test.go) |
| HTTP daemon and CLI | Local health/version endpoints, graceful shutdown, and CLI help/version/status output | [Daemon](cmd/svargad/) · [CLI](cmd/svargactl/) |

The implementation index in [Proof of Work](docs/PROOF_OF_WORK.md) links the relevant source files and tests.

## Architecture

<p align="center">
  <img src="./assets/svarga-mesh-architecture.svg" width="100%" alt="Svarga Mesh Core component architecture">
</p>

The architecture diagram represents package boundaries, not a fully integrated runtime:

- The coordinator is exercised in-process through package tests; the daemon does not expose it as an API.
- The CLI does not currently manage or query the daemon.
- The WAL is a local storage primitive, not a replicated Raft log.
- Consensus role/term/vote transitions and local RPC handlers exist; term/vote metadata is persisted separately, while the in-memory log is not durable or peer-replicated.
- The fencing guard protects state inside one process; it is not a distributed lock.
- The audit chain is in memory and is not externally anchored.

See [Architecture Notes](docs/ARCHITECTURE.md) for package responsibilities, invariants and planned delivery stages.

## Run and verify locally

### Requirements

- Go 1.26.4 (as declared in [go.mod](go.mod))
- Git

The module currently declares no third-party Go dependencies.

### Clone and run checks

~~~sh
git clone https://github.com/kunalnios44-ctrl/svarga-mesh-core.git
cd svarga-mesh-core

go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go build ./...
~~~

Check formatting without changing files:

~~~sh
gofmt -l $(git ls-files -- '*.go')
~~~

## Continuous integration

The [CI workflow](.github/workflows/ci.yml) runs on pushes and pull requests targeting `main`, as well as manual dispatch and version tags.

| Job | Verification |
|---|---|
| Functional tests and race detection | `go test -count=1 ./...` and `go test -race -count=1 ./...` |
| Formatting and static analysis | Tracked Go-file `gofmt` check and `go vet ./...` |
| Build and resource measurement | `go build ./...`, test execution/RAM measurement and resource-report upload |
| Container build and publish | Multi-platform image build and GHCR publish after the verification jobs pass |

### Latest verified CI checkpoint

The latest observed successful run before the current source updates was [CI run #49821426484](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/runs/49821426484), for commit `7ab005a4532ee1921461ae63dcce607a6cef0868` on 16 December 2026. All four jobs completed successfully.

That result applies only to the linked commit. The coordinator, metadata-store, asset and documentation changes in later commits require a fresh CI run; this earlier success does not verify those changes.

## Container image

After the required verification jobs pass on an eligible push, the workflow builds and publishes the daemon image to GitHub Container Registry for `linux/amd64` and `linux/arm64`.

~~~sh
docker pull ghcr.io/kunalnios44-ctrl/svarga-mesh-core:latest
docker run --rm -p 8080:8080 ghcr.io/kunalnios44-ctrl/svarga-mesh-core:latest
~~~

Then query the local daemon endpoints shown above.

The container packages the current daemon; it does not add peer replication, distributed consensus or a cluster management API. [View published packages](https://github.com/users/kunalnios44-ctrl/packages?repo_name=svarga-mesh-core).

## Repository structure

~~~text
svarga-mesh-core/
├── .github/workflows/ci.yml
├── assets/
│   ├── svarga-mesh-banner.svg
│   └── svarga-mesh-architecture.svg
├── cmd/
│   ├── svargactl/
│   └── svargad/
├── docs/
│   ├── ARCHITECTURE.md
│   ├── PROOF_OF_WORK.md
│   └── VERIFICATION_LOG.md
├── internal/
│   ├── audit/
│   ├── consensus/
│   ├── controlplane/
│   ├── fencing/
│   ├── lease/
│   ├── policy/
│   ├── statemachine/
│   └── wal/
├── scenarios/
├── Dockerfile
├── LICENSE
└── go.mod
~~~

## Remaining engineering work

The following capabilities are not implemented yet and are required before describing this as a distributed control-plane system:

- Peer-to-peer RPC, authenticated peer identity and protocol validation.
- Raft `RequestVote` and `AppendEntries` request handling.
- Election timers, heartbeats, leader changes and quorum accounting.
- Replicated log, quorum commit and committed state-machine application.
- Persistent consensus term/vote and replicated-log crash recovery.
- Snapshot creation, restore, log compaction and membership changes.
- Multi-node partition, crash and recovery tests.
- Resource-side distributed fencing and production operational controls.

This is an active engineering project, not a production consensus database. Do not use it as the sole authority for critical writes.

## Development environment and authorship

This project has been developed independently, with the development workflow using Go on an Android device through Termux. The repository's source code, tests, commits and CI logs are the evidence reviewers should use to assess the work.

AI assistance has been used in parts of planning, code review, debugging and documentation. This is disclosed openly. AI-assisted text is not implementation evidence and does not mean an AI independently executed commands on the development device or ran checks that are not recorded in the repository.

## About

**Kunal Kashyap**  
Go · Backend Engineering · Distributed Systems Foundations · Platform Engineering

- GitHub: [kunalnios44-ctrl](https://github.com/kunalnios44-ctrl)
- Email: [kunalnios44@gmail.com](mailto:kunalnios44@gmail.com)

[Source repository](https://github.com/kunalnios44-ctrl/svarga-mesh-core) · [Commit history](https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main) · [GitHub Actions](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions)

---

<p align="center"><strong>Inspectable implementation. Explicit boundaries. Verifiable engineering evidence.</strong></p>
