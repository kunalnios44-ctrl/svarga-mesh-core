# Svarga Mesh Core

<p align="center">
  <img src="./assets/svarga-mesh-banner.svg" width="100%" alt="Svarga Mesh Core engineering banner">
</p>

<p align="center">
  <strong>Go · Distributed Systems Foundations · Durable Storage · Control-Plane Primitives</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.26.4-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.26.4">
  <img src="https://img.shields.io/badge/Git-Version_Control-F05032?style=for-the-badge&logo=git&logoColor=white" alt="Git version control">
  <img src="https://img.shields.io/badge/GitHub_Actions-CI%2FCD-2088FF?style=for-the-badge&logo=githubactions&logoColor=white" alt="GitHub Actions">
  <img src="https://img.shields.io/badge/Termux-Android_Development-000000?style=for-the-badge&logo=android&logoColor=white" alt="Termux development environment">
  <img src="https://img.shields.io/badge/Dependencies-Go_Standard_Library-5B8C5A?style=for-the-badge" alt="No third-party Go module dependencies">
</p>

<p align="center">
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/ci.yml">
    <img src="https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/ci.yml/badge.svg?branch=main" alt="GitHub Actions verification status">
  </a>
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main">
    <img src="https://img.shields.io/github/last-commit/kunalnios44-ctrl/svarga-mesh-core?style=for-the-badge&label=LAST%20COMMIT" alt="Latest commit">
  </a>
</p>

<p align="center">
  <a href="docs/ARCHITECTURE.md">Architecture</a> ·
  <a href="docs/PROOF_OF_WORK.md">Proof of Work</a> ·
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions">CI Runs</a> ·
  <a href="https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main">Commit History</a>
</p>

---

## Project overview

Svarga Mesh Core is a Go engineering project for implementing and testing lower-level components that a distributed control plane may need. The repository currently contains local storage, state and safety primitives, a small local daemon, a local CLI, and an in-process control-plane workflow.

The implementation is incremental. A package being present does not mean that a complete distributed protocol or production service exists.

## Tooling and engineering workflow

The project is developed with Go 1.26.4 in an Android Termux environment and versioned with Git. GitHub Actions provides the repository's automated verification workflow.

| Tool / practice | How it is used |
|---|---|
| Go 1.26.4 | Implementation, package tests and builds |
| Git | Version history and reviewable changes |
| GitHub Actions | Automated checks on pushes and pull requests to `main` |
| gofmt | Formatting check for tracked Go source |
| go vet | Static analysis checks |
| go test | Package test suite |
| Go race detector | Race-enabled test run |
| go build | Build verification |

The Go module currently declares no third-party dependencies. See [go.mod](go.mod) and the [verification workflow](.github/workflows/ci.yml).

## Live Verification & Demonstration

<p align="center">
  <img src="./assets/svarga-mesh-core-tests-1.gif" width="100%" alt="Recorded local Go test execution in Termux">
</p>

The GIF above is a **recorded local demonstration**, not a live application or a simulated dashboard. The live status badge at the top of this README is provided by GitHub Actions and reflects the workflow status for the default branch.

### Verified CI evidence

Baseline run before this README update — **12 December 2026**:

- **Workflow:** [CI run #48945220190](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/runs/48945220190)
- **Revision:** `1aa7b3a3b45a9a1205ed9f4c2ff1fe8bcd607856`
- **Overall result:** **Success**
- **Formatting and static analysis:** `gofmt` and `go vet ./...` — **Success**
- **Functional tests and race detection:** `go test -count=1 ./...` and `go test -race -count=1 ./...` — **Success**
- **Build and resource measurement:** `go build ./...`, test execution measurement and report upload — **Success**

The run includes a `go-test-resource-report` artifact. Open the [exact workflow run](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/runs/48945220190) to inspect its job logs and artifact. Resource measurements are not copied into this README as permanent performance claims.

To reproduce the checks locally from the repository root:

```sh
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go build ./...
```

## Container image (GitHub Packages)

The existing CI workflow publishes a multi-platform container image to GitHub Container Registry **only after all three verification jobs pass**.

**Image:** `ghcr.io/kunalnios44-ctrl/svarga-mesh-core`

After the first successful publish:

```sh
docker pull ghcr.io/kunalnios44-ctrl/svarga-mesh-core:latest
docker run --rm -p 8080:8080 ghcr.io/kunalnios44-ctrl/svarga-mesh-core:latest
curl http://127.0.0.1:8080/healthz
curl http://127.0.0.1:8080/version
```

The image packages the current `svargad` daemon only. Its HTTP endpoints provide local process health and version information; they do not provide peer replication, a cluster API, or a production-ready distributed control plane. The image is not available until the publish job completes successfully.

[View this repository's packages](https://github.com/users/kunalnios44-ctrl/packages?repo_name=svarga-mesh-core).

## Architecture

<p align="center">
  <img src="./assets/svarga-mesh-architecture.svg" width="100%" alt="Current Svarga Mesh Core component architecture">
</p>

The diagram represents current source packages. The CLI is not connected to the daemon through a management API. There is no peer replication or multi-node control plane in this revision.

## Implemented components

- **Disk WAL** — Length-prefixed records, CRC32 integrity, append sync and incomplete-tail recovery. ([source](internal/wal/))
- **Consensus state** — In-memory Raft role, term and vote state; metadata is stored separately. ([source](internal/consensus/))
- **Fencing** — Mutex-protected monotonic epoch guard and stale-epoch rejection. ([source](internal/fencing/))
- **State machine** — Explicit deterministic state transitions and event replay. ([source](internal/statemachine/))
- **Lease lifecycle** — Admission, activation, expiry, revocation and failure transitions. ([source](internal/lease/))
- **Policy engine** — Workload allowlist, SHA-256 digest validation, TTL bounds and egress allowlist. ([source](internal/policy/))
- **Audit log** — In-memory SHA-256-linked records with integrity verification and synchronized access. ([source](internal/audit/))
- **Local coordinator** — In-process policy, lease and audit workflow. ([source](internal/controlplane/))
- **Daemon** — Local HTTP health/version endpoints and signal-aware shutdown. ([source](cmd/svargad/))
- **CLI** — Local version/help and explicitly disconnected status commands. ([source](cmd/svargactl/))

## Repository layout

```text
svarga-mesh-core/
├── .github/workflows/ci.yml
├── Dockerfile
├── assets/
│   ├── svarga-mesh-banner.svg
│   └── svarga-mesh-architecture.svg
├── cmd/
│   ├── svargactl/
│   └── svargad/
├── docs/
│   ├── ARCHITECTURE.md
│   └── PROOF_OF_WORK.md
├── internal/
│   ├── audit/
│   ├── consensus/
│   ├── controlplane/
│   ├── fencing/
│   ├── lease/
│   ├── policy/
│   ├── statemachine/
│   └── wal/
└── go.mod
```

## Verification

Run from the repository root with Go 1.26.4:

```sh
gofmt -w $(find . -name '*.go' -type f)
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
go build ./...
```

GitHub Actions runs the formatting check, vet, standard tests, race-enabled tests and build on pushes and pull requests targeting `main`.

- [Verification workflow](.github/workflows/ci.yml)
- [All workflow runs](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions)

A passing workflow proves only that the configured checks passed for that revision. It is not a production-readiness or distributed-consensus certification.

## Current engineering boundaries

The following capabilities are not implemented as a complete distributed system:

- Peer-to-peer RPC and authenticated peer identity
- RequestVote / AppendEntries protocol handling
- Election timers, heartbeats and quorum accounting
- Replicated log and quorum commit
- Snapshot creation, restore and log compaction
- Cluster membership changes
- Consensus-backed persistent term/vote integration
- Multi-node partition, crash and recovery testing
- Resource-side distributed fencing

The audit chain is in-memory, not persistent external audit storage. The coordinator is a local workflow, not a networked control plane. The daemon health endpoint reports process health only; it does not report cluster health. The CLI status command does not query a running daemon.

Do not use this repository as a production consensus database or as the sole authority for critical writes.

## Documentation and evidence

- [Architecture notes](docs/ARCHITECTURE.md)
- [Proof of Work and verification evidence](docs/PROOF_OF_WORK.md)
- [Verification log — dated CI evidence](docs/VERIFICATION_LOG.md)
- [Commit history](https://github.com/kunalnios44-ctrl/svarga-mesh-core/commits/main)
- [Automated CI history](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions)

Source code, tests, Git history and CI runs are the evidence for this project. Descriptions and diagrams explain those artifacts; they do not replace them.

## AI assistance and verification disclosure

AI assistance has been used during parts of planning, code review, debugging and documentation. This is stated openly rather than presenting AI-assisted text as implementation evidence.

AI assistance does not mean that an AI system independently executed commands on the development device. Actual implementation and verification evidence must be checked in the source files, tests, commit history and workflow logs. Only checks that have actually completed successfully for a specific revision should be described as passing.

## Contact

<p align="center">
  <a href="mailto:kunalnios44@gmail.com">
    <img src="https://img.shields.io/badge/Email-Contact-D14836?style=for-the-badge" alt="Email">
  </a>
  <a href="https://github.com/kunalnios44-ctrl">
    <img src="https://img.shields.io/badge/🐙-GitHub-181717?style=for-the-badge" alt="GitHub profile">
  </a>
</p>

<p align="center">
  ✉️ <a href="mailto:kunalnios44@gmail.com">kunalnios44@gmail.com</a><br>
  🐙 <a href="https://github.com/kunalnios44-ctrl">kunalnios44-ctrl</a>
</p>

## Development environment

- Device workflow: Android with Termux.
- Language/toolchain: Go 1.26.4.
- Module: `github.com/kunalnios44-ctrl/svarga-mesh-core`.
- External Go module dependencies: none currently declared.

## Tools & Technologies Used

The following list reflects tools present in the repository workflow and technologies used by the current implementation.

<p align="left">
  <img src="https://img.shields.io/badge/Go-1.26.4-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go 1.26.4">
  <img src="https://img.shields.io/badge/Git-Version_Control-F05032?style=for-the-badge&logo=git&logoColor=white" alt="Git">
  <img src="https://img.shields.io/badge/GitHub-Actions-2088FF?style=for-the-badge&logo=githubactions&logoColor=white" alt="GitHub Actions">
  <img src="https://img.shields.io/badge/Termux-Android_Environment-000000?style=for-the-badge&logo=android&logoColor=white" alt="Termux">
  <img src="https://img.shields.io/badge/Go_Standard_Library-No_Third--Party_Modules-5B8C5A?style=for-the-badge&logo=go&logoColor=white" alt="Go standard library">
</p>

### Verification tools

- `gofmt` — Go source formatting.
- `go vet` — static analysis.
- `go test` — package tests.
- `go test -race` — race-enabled tests.
- `go build` — package build verification.

### Engineering areas implemented

- Local disk Write-Ahead Logging (WAL) and metadata persistence.
- Raft-inspired consensus term, role and vote state foundations.
- State-machine transitions and deterministic event replay.
- Lease lifecycle and local fencing epochs.
- Workload policy evaluation and audit hash-chain primitives.
- In-process control-plane coordination.
- Local Go HTTP daemon and command-line interface.

These labels describe the current source and repository workflow. They do not imply a completed multi-node Raft cluster, production deployment, or distributed control plane.

---

<p align="center">
  <strong>Kunal Kashyap</strong><br>
  Go · Distributed Systems · Cloud Infrastructure · DevSecOps
</p>
