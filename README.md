# Svarga Mesh Core

**Go · Distributed Systems Foundations · Platform Engineering**

[![CI](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.26.4-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Dependencies](https://img.shields.io/badge/Go%20dependencies-standard%20library-5B8C5A)](go.mod)

Svarga Mesh Core is an independently developed Go engineering project focused on distributed infrastructure foundations, local durability, state management, policy evaluation, consensus primitives, and control-plane architecture.

The project emphasizes engineering transparency and verifiable implementation. Source code, automated tests, architecture documentation, commit history, and continuous integration results provide direct evidence of implementation decisions and development progress.

The objective is to build a clear, testable foundation for reliable infrastructure systems while maintaining explicit architectural boundaries and well-defined engineering responsibilities.

> **Engineering scope:** The current implementation provides single-node control-plane primitives and local coordination capabilities. Distributed consensus, peer replication, quorum-based commits, and production-grade cluster operations remain part of the engineering roadmap.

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

Svarga Mesh Core brings together foundational engineering components relevant to Go backend development, platform engineering, infrastructure reliability, and distributed-systems architecture.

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

The implementation index in [Proof of Work](docs/PROOF_OF_WORK.md) provides direct references to the corresponding source files and automated tests.

## Architecture

<p align="center">
  <img src="./assets/svarga-mesh-architecture.svg" width="100%" alt="Svarga Mesh Core component architecture">
</p>

The architecture separates implementation responsibilities into focused packages with explicit boundaries.

Current runtime and integration characteristics:

- The coordinator is exercised in-process through package tests; the daemon does not expose it as an API.
- The CLI provides help, version, and informational status output; it does not currently manage or query the daemon.
- The WAL provides local durable storage primitives and is not yet a replicated Raft log.
- Consensus role/term/vote transitions and local RPC handlers are implemented. Term/vote metadata is persisted separately, while the in-memory log is not yet durable or peer-replicated.
- The fencing guard provides process-local monotonic epoch protection rather than distributed locking.
- The audit chain provides in-memory SHA-256-linked integrity verification and is not externally anchored.

These boundaries establish a clear foundation for extending the architecture without overstating current runtime capabilities.

See [Architecture Notes](docs/ARCHITECTURE.md) for package responsibilities, invariants and planned delivery stages.

## Run and verify locally

### Requirements

- Go 1.26.4 (as declared in [go.mod](go.mod))
- Git

The module currently declares no third-party Go dependencies and uses the Go standard library.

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

These commands provide a reproducible local verification workflow covering functional tests, race detection, static analysis, compilation, and Go formatting.

## Continuous integration

The [CI workflow](.github/workflows/ci.yml) runs on pushes and pull requests targeting `main`, as well as manual dispatch and version tags.

| Job | Verification |
|---|---|
| Functional tests and race detection | `go test -count=1 ./...` and `go test -race -count=1 ./...` |
| Formatting and static analysis | Tracked Go-file `gofmt` check and `go vet ./...` |
| Build and resource measurement | `go build ./...`, test execution/RAM measurement and resource-report upload |
| Container build and publish | Multi-platform image build and GHCR publish after the verification jobs pass |

### CI verification status

The live GitHub Actions badge at the top of this README reflects the workflow status for the `main` branch.

The CI pipeline provides automated verification across:

- Functional correctness through Go tests.
- Concurrent execution safety through race detection.
- Consistent Go formatting.
- Static analysis using `go vet`.
- Successful compilation.
- Test execution and resource measurements.
- Multi-platform container build and publishing when the required verification jobs pass.

**Verification principle:** A successful historical run is evidence for its specific commit. New changes require their own successful CI execution before being described as verified.

For complete execution records and historical verification results, see:

- [GitHub Actions](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions)
- [Verification Log](docs/VERIFICATION_LOG.md)

## Container image

After the required verification jobs pass on an eligible push, the workflow builds and publishes the daemon image to GitHub Container Registry for `linux/amd64` and `linux/arm64`.

~~~sh
docker pull ghcr.io/kunalnios44-ctrl/svarga-mesh-core:latest
docker run --rm -p 8080:8080 ghcr.io/kunalnios44-ctrl/svarga-mesh-core:latest
~~~

Then query the local daemon endpoints shown above.

The container packages the current daemon and provides a consistent deployment artifact for local execution.

The container does not independently introduce peer replication, distributed consensus or a cluster management API.

[View published packages](https://github.com/users/kunalnios44-ctrl/packages?repo_name=svarga-mesh-core).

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

## Engineering roadmap

The following engineering areas define the next stages of development toward a fully distributed control-plane architecture.

### Distributed communication

- Peer-to-peer RPC, authenticated peer identity and protocol validation.
- Complete Raft `RequestVote` and `AppendEntries` request handling.

### Consensus and replication

- Election timers, heartbeats, leader changes and quorum accounting.
- Replicated log, quorum commit and committed state-machine application.
- Persistent consensus term/vote and replicated-log crash recovery.
- Snapshot creation, restore, log compaction and membership changes.

### Reliability and operational maturity

- Multi-node partition, crash and recovery tests.
- Resource-side distributed fencing and production operational controls.

These milestones extend the existing single-node control-plane primitives toward distributed coordination, stronger durability guarantees, and operational reliability.

The implementation will continue to distinguish completed functionality from planned capabilities, with source code and test evidence accompanying engineering progress.

## Development environment and authorship

Svarga Mesh Core is an independently developed Go engineering project.

Development is carried out on an Android device using **Termux**, with Go serving as the primary implementation language.

The development workflow emphasizes direct source-code implementation, testing, debugging, version control, and automated CI verification.

The repository provides inspectable engineering evidence through:

- Go source code and package organization.
- Unit and integration-oriented tests.
- Architecture and implementation documentation.
- Git commit history.
- GitHub Actions verification records.

AI assistance has been used selectively for planning, code review, debugging, and technical documentation. Implementation evidence remains the actual repository source, tests, commits, and recorded CI results.

## About

**Kunal Kashyap**  
Go · Backend Engineering · Distributed Systems Foundations · Platform Engineering

- GitHub: [kunalnios44-ctrl](https://github.com/kunalnios44-ctrl)
- Email: [kunalnios44@gmail.com](mailto:kunalnios44@gmail.com)

[Source repository](https://github.com/kunalnios44-ctrl/svarga-mesh-core) · [Commit history](https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main) · [GitHub Actions](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions)

---

<p align="center">
  <strong>Inspectable implementation. Explicit architecture. Verifiable engineering.</strong>
</p>
