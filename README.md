# Svarga Mesh Core

A Go project exploring the local building blocks behind a distributed control plane: durable records, state transitions, lease handling, policy checks, audit records, and a small local daemon.

<p align="center">
  <img src="./assets/svarga-mesh-banner.svg" width="100%" alt="Svarga Mesh Core engineering banner">
</p>

<p align="center">
  <strong>Go · Distributed Systems Foundations · Local Durability · Control-Plane Primitives</strong>
</p>

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/ci.yml">
    <img src="https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/ci.yml/badge.svg?branch=main" alt="GitHub Actions status">
  </a>
  <img src="https://img.shields.io/badge/Go-1.26.4-00ADD8?logo=go&logoColor=white" alt="Go 1.26.4">
  <img src="https://img.shields.io/badge/License-MIT-blue.svg" alt="MIT License">
  <img src="https://img.shields.io/badge/Dependencies-Standard_Library-5B8C5A" alt="Go standard library">
</p>

<p align="center">
  <a href="docs/ARCHITECTURE.md">Architecture</a> ·
  <a href="docs/PROOF_OF_WORK.md">Implementation evidence</a> ·
  <a href="docs/VERIFICATION_LOG.md">Verification log</a> ·
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions">Actions</a> ·
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main">Commit history</a>
</p>

---

## What this repository is

Svarga Mesh Core is an engineering project for implementing and testing selected foundations that may be useful in a distributed control-plane system.

The current codebase includes local storage and state primitives, an in-process coordinator, a local command-line program, and a small HTTP daemon. These pieces are useful for exploring durability, state safety, policy decisions, and testable component boundaries.

**This is not a complete distributed system or a production-ready Raft implementation.** In particular, the repository does not yet implement peer replication, quorum-based commits, or a networked cluster control plane. The implementation status and limits are documented below rather than implied by the project name.

## Current capabilities

| Component | What the current implementation does |
|---|---|
| Disk WAL | Writes length-prefixed records, checks CRC32 integrity, syncs appends, and recovers from an incomplete final record. |
| Consensus state | Models in-memory Raft role, term, and vote transitions, including stale-term rejection and same-term vote preservation. |
| Consensus metadata | Stores metadata using JSON and temporary-file replacement. |
| State machine | Applies explicit state transitions and supports deterministic event replay. |
| Fencing guard | Uses a mutex-protected monotonic epoch to reject stale epochs inside the local process. |
| Lease lifecycle | Models admission, activation, expiry, revocation, and failure transitions. |
| Policy engine | Checks workload allowlists, SHA-256 digest format, TTL bounds, and permitted egress targets; issues an ephemeral local capability token after a successful evaluation. |
| Audit chain | Maintains synchronized, in-memory SHA-256-linked records and verifies record integrity. |
| Local coordinator | Runs policy, lease, and audit steps together in one process. |
| Daemon | Serves local HTTP health and version endpoints and supports signal-aware shutdown. |
| CLI | Provides local help, version, and status output. The status command explicitly reports that it is not connected to a running control plane. |

See [Proof of Work](docs/PROOF_OF_WORK.md) for links to the implementation and tests for each area.

## Architecture

<p align="center">
  <img src="./assets/svarga-mesh-architecture.svg" width="100%" alt="Svarga Mesh Core current component architecture">
</p>

The diagram describes package boundaries, not a fully connected runtime. The CLI does not currently manage the daemon through an API. The coordinator is exercised in-process through package tests and is not served by the daemon.

More detail: [Architecture notes](docs/ARCHITECTURE.md).

## Run locally

### Requirements

- Go 1.26.4
- Git
- A supported Go development environment

The project has been developed using Go in an Android Termux environment. The repository's Go module currently declares no third-party module dependencies.

### Get the source and run checks

```sh
git clone https://github.com/kunalnios44-ctrl/svarga-mesh-core.git
cd svarga-mesh-core

go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go build ./...
```

To check formatting without modifying files:

```sh
gofmt -l $(git ls-files -- '*.go')
```

The CI workflow performs its own tracked-file formatting check and fails if any Go source file needs formatting.

### Run the local daemon

Build and start the daemon:

```sh
go run ./cmd/svargad
```

In another terminal, check its local endpoints:

```sh
curl http://127.0.0.1:8080/healthz
curl http://127.0.0.1:8080/version
```

The daemon's health endpoint reports local process health only. It does not report peer connectivity, cluster health, quorum, or application readiness.

The CLI can be built and inspected with:

```sh
go run ./cmd/svargactl help
go run ./cmd/svargactl version
go run ./cmd/svargactl status
```

The status command is informational; it does not query or control the daemon.

## Automated verification

The [GitHub Actions workflow](.github/workflows/ci.yml) runs three verification jobs on pushes and pull requests targeting `main`:

1. **Functional tests and race detection** — `go test -count=1 ./...` and `go test -race -count=1 ./...`.
2. **Formatting and static analysis** — tracked Go source formatting check and `go vet ./...`.
3. **Build and resource measurement** — `go build ./...`, test-suite execution and peak-RAM measurement, followed by upload of a resource report.

For eligible pushes to `main` and version tags, a fourth job builds and publishes the daemon container image after all three verification jobs succeed. The image build targets `linux/amd64` and `linux/arm64`.

### Latest verified workflow run

<details>
<summary>Run #49477959071 — 15 December 2026</summary>

- Branch: `main`
- Revision: `5ca8fe40f5d9a177d467eb4c40f7e1c69053ea33`
- Workflow: **CI**
- Overall result: **Success**
- Functional tests and race detection: **Success**
- Formatting and static analysis: **Success**
- Build and resource measurement/report upload: **Success**
- Multi-platform container build and GHCR publish: **Success**

[Open the exact GitHub Actions run](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/runs/49477959071).

This verification applies only to the revision shown above. A later commit needs its own successful workflow run before that newer revision can be described as verified. The resource report is a run-specific artifact; its measurements are not presented here as permanent performance claims.

</details>

## Container image

The workflow publishes the daemon image to GitHub Container Registry after the three verification jobs pass.

```sh
docker pull ghcr.io/kunalnios44-ctrl/svarga-mesh-core:latest
docker run --rm -p 8080:8080 ghcr.io/kunalnios44-ctrl/svarga-mesh-core:latest
```

Then, from the host:

```sh
curl http://127.0.0.1:8080/healthz
curl http://127.0.0.1:8080/version
```

The image contains the current `svargad` daemon. It does not add peer replication, a cluster API, or distributed consensus capabilities.

[View published packages](https://github.com/users/kunalnios44-ctrl/packages?repo_name=svarga-mesh-core).

## Repository layout

```text
svarga-mesh-core/
├── .github/workflows/ci.yml
├── assets/
│   ├── svarga-mesh-banner.svg
│   ├── svarga-mesh-architecture.svg
│   └── svarga-mesh-core-tests-1.gif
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
```

## Current limitations

The following work remains before this could be considered a distributed control-plane implementation:

- Peer-to-peer RPC, authenticated peer identity, and protocol validation.
- Raft `RequestVote` and `AppendEntries` handling.
- Election timers, heartbeats, leader changes, and quorum accounting.
- Replicated log, quorum commit, and state-machine integration.
- Persistent consensus term/vote integration and crash-safe recovery.
- Snapshot creation, restore, log compaction, and membership changes.
- Multi-node partition, crash, and recovery tests.
- Resource-side distributed fencing and production operational controls.

There are also important local boundaries: the audit chain is in memory, the coordinator is an in-process workflow, the fencing guard is not a distributed lock, and daemon health is not cluster health.

**Do not use this repository as a production consensus database or as the sole authority for critical writes.** Any future production use would require the missing distributed-safety work, operational hardening, and independent review.

## Development and contribution notes

Changes should remain reviewable and backed by source-level tests. For implementation details, start with the relevant package and its tests, then consult the architecture and proof-of-work documents.

- [Source code](https://github.com/kunalnios44-ctrl/svarga-mesh-core)
- [Commit history](https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main)
- [CI history](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions)
- [MIT License](LICENSE)

## AI assistance disclosure

AI assistance has been used during parts of planning, code review, debugging, and documentation. This is disclosed openly. The repository's source code, tests, commit history, and CI logs are the evidence for implementation and verification; AI-assisted text is not implementation evidence.

This disclosure does not mean an AI system independently performed development work on the device or ran checks that are not shown in the repository.

## Contact

- **Email:** [kunalnios44@gmail.com](mailto:kunalnios44@gmail.com)
- **GitHub:** [kunalnios44-ctrl](https://github.com/kunalnios44-ctrl)

---

<p align="center">
  <strong>Kunal Kashyap</strong><br>
  Go · Distributed Systems Foundations · Cloud Infrastructure
</p>
