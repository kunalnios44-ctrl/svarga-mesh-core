<div align="center">

<img src="assets/svarga-mesh-banner.svg" alt="Svarga Mesh Core" width="100%" />

# SVARGA MESH CORE

### Control-plane foundations for reliable workload orchestration.

[![CI](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/License-Proprietary-64748b)](LICENSE)

**Go · Local WAL · Policy Engine · Leases · Audit Chain · Consensus Foundations**

[Architecture](#-architecture) · [Features](#-implemented-foundations) · [Quick start](#-quick-start) · [API](#-http-api) · [Limitations](#-honest-scope)

</div>

---

## ✦ Overview

Svarga Mesh Core is an engineering project written in **Go**. It brings together local durability primitives, policy evaluation, workload lease management, hash-linked audit records, and early Raft-style consensus components.

The goal is to make the system's behavior inspectable: source code, tests, architecture notes, and CI results are the evidence. This repository is an evolving implementation—not a claim of a finished distributed platform.

## ◈ Implemented foundations

<table>
<tr>
<td width="50%" valign="top">

### 🧭 Policy evaluation
- Workload allowlist checks
- SHA-256 artifact digest validation
- TTL bounds
- Egress target allowlist
- Ephemeral capability token generation

</td>
<td width="50%" valign="top">

### 🔐 Lease lifecycle
- Lease admission and activation
- Expiry and revocation transitions
- Failure-state handling
- Duplicate lease protection
- Coordinator-level synchronization

</td>
</tr>
<tr>
<td width="50%" valign="top">

### 🧾 Audit records
- SHA-256-linked records
- Tamper detection within the in-memory chain
- Synchronized concurrent access
- Defensive record copies

</td>
<td width="50%" valign="top">

### 💾 Local durability
- Append-only WAL records
- Length and CRC32 validation
- Append synchronization
- Incomplete-tail recovery
- Persisted consensus term/vote metadata

</td>
</tr>
<tr>
<td width="50%" valign="top">

### ⚖️ Consensus foundations
- Role, term, and vote state
- RequestVote and AppendEntries handlers
- Log-prefix and conflict checks
- Commit-index bookkeeping

</td>
<td width="50%" valign="top">

### 🧩 Runtime and tooling
- HTTP daemon with graceful shutdown
- Health and version endpoints
- JSON API for policy, leases, audit, and status
- CLI for status, leases, audit, and policy requests
- Fault-scenario simulation command

</td>
</tr>
</table>

## ⌘ Architecture

```mermaid
flowchart TB
    OP[Operator] --> CLI[svargactl]
    CLI --> HTTP[svargad HTTP API]
    HTTP --> CP[In-process Coordinator]
    CP --> POLICY[Policy Engine]
    CP --> LEASE[Lease Lifecycle]
    CP --> AUDIT[Audit Chain]
    CONS[Consensus State] --> META[Metadata Store]
    CONS --> WAL[Local WAL]
    SIM[Fault Simulator] --> REPORT[Scenario Report]
```

The diagram shows the current code boundaries. It does **not** imply that the components form a replicated multi-node cluster.

## 🚀 Quick start

**Requirements:** Go 1.23+ for local development, or Docker with Compose v2.

```bash
git clone https://github.com/kunalnios44-ctrl/svarga-mesh-core.git
cd svarga-mesh-core
```

Start the local daemon with Docker Compose:

```bash
docker compose up --build -d
```

Check the service:

```bash
curl --fail http://127.0.0.1:8080/healthz
curl --fail http://127.0.0.1:8080/version
```

Stop it:

```bash
docker compose down
```

To run the published image directly instead of using Compose, keep the unauthenticated API bound to host loopback:

```bash
docker run --rm -p 127.0.0.1:8080:8080 ghcr.io/kunalnios44-ctrl/svarga-mesh-core:latest
```

Do not change the host binding to `0.0.0.0` or expose this API to an untrusted network.

## ⇄ HTTP API

| Method | Endpoint | Purpose |
|:--|:--|:--|
| `GET` | `/healthz` | Process health |
| `GET` | `/version` | Service version |
| `POST` | `/v1/policy/evaluate` | Evaluate a policy request |
| `GET` | `/v1/leases` | List in-memory leases |
| `POST` | `/v1/leases` | Evaluate and admit a lease |
| `GET` | `/v1/audit` | Read in-memory audit records |
| `GET` | `/v1/consensus/status` | Read local consensus state |

Requests use JSON. The daemon limits request bodies to 1 MiB, rejects unknown JSON fields, and validates lease TTL values between 1 and 900 seconds.

### Example policy request

```json
{
  "lease_id": "lease-demo-001",
  "workload_id": "demo-worker",
  "artifact_digest": "sha256:REPLACE_WITH_64_HEX_CHARACTERS",
  "ttl_seconds": 300,
  "egress_targets": ["registry.example.com:443"]
}
```

Send it to the policy endpoint:

```bash
curl -X POST http://127.0.0.1:8080/v1/policy/evaluate \
  -H "Content-Type: application/json" \
  --data @request.json
```

The example digest is a placeholder; replace it with a valid SHA-256 digest before testing.

## 🛠 CLI

Build the CLI:

```bash
go build -o ./bin/svargactl ./cmd/svargactl
```

Available commands:

```bash
./bin/svargactl --server http://127.0.0.1:8080 consensus status
./bin/svargactl --server http://127.0.0.1:8080 leases
./bin/svargactl --server http://127.0.0.1:8080 audit
cat request.json | ./bin/svargactl policy evaluate
```

The server URL can also be supplied through `SVARGA_SERVER_URL`.

## 🧪 Local verification

Run from the repository root:

```bash
gofmt -l $(git ls-files -- '*.go')
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go build ./...
```

GitHub Actions defines functional tests, race detection, formatting and static checks, build/resource checks, and a container publishing job. Review the [Actions history](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions) for the result tied to the exact commit being evaluated. A workflow definition or an older successful run is not evidence that the latest revision passed.

## 🛡 Security note

> **The HTTP API currently has no authentication or authorization layer.**

Compose and the documented Docker command bind the published port to host loopback. This limits network exposure by default; it does not secure the API against other local processes or users.

**Do not publish this API to public or untrusted networks** until authentication, authorization, and transport security are implemented and tested.

## ⚠️ Honest scope

Svarga Mesh Core is an early-stage set of distributed-systems foundations. It is **not production-ready** and is **not a complete Raft implementation**.

The current code does not provide:
- Peer-to-peer network transport and replicated log
- Election timers, heartbeat orchestration, or leader changes
- Quorum-based commit and durable replicated-log recovery
- Snapshots or cluster membership changes
- Authenticated peer communication
- A persistent audit store or distributed lease authority

The WAL and consensus metadata are local storage primitives. The audit chain and lease state are in memory. The Raft-style handlers and state transitions are foundations for further work, not a functioning high-availability cluster.

## 📚 Project notes

- [Architecture notes](docs/ARCHITECTURE.md)
- [Proof of work and verification evidence](docs/PROOF_OF_WORK.md)
- [CI workflow](.github/workflows/ci.yml)

## Disclosure

AI assistance was used during parts of planning, code review, debugging, and documentation. The implementation should be evaluated through the source, tests, commit history, and linked CI evidence—not through marketing claims.

---

<div align="center">

**Built with Go. Documented with engineering honesty.**

<sub>Svarga Mesh Core · Independent engineering project</sub>

</div>
