<div align="center">

<img src="assets/svarga-mesh-banner.svg" alt="Svarga Mesh Core" width="100%" />

# SVARGA MESH CORE

### Local-first control-plane and distributed-systems foundations in Go.

[![CI](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/License-Proprietary-64748b)](LICENSE)

**Go · Write-Ahead Log · Consensus State · Fencing · Leases · Policy · Audit**

[Architecture](#architecture) · [Capabilities](#implemented-capabilities) · [Quick start](#quick-start) · [HTTP API](#http-api) · [Verification](#verification) · [Limitations](#honest-scope)

</div>

---

## Overview

Svarga Mesh Core is an independent Go engineering project exploring the foundations behind reliable workload coordination: local persistence, consensus-state transitions, policy evaluation, lease lifecycles, fencing epochs and auditability.

The repository is intentionally explicit about the boundary between implemented local behavior and future distributed guarantees. It is **not a production-ready distributed platform or a complete Raft cluster**.

## Architecture

<img src="assets/svarga-mesh-architecture.svg" alt="Svarga Mesh Core architecture" width="100%" />

The daemon exposes local HTTP endpoints and composes policy, lease and audit operations in-process. Consensus state and its local storage primitives are separate foundations. The current system does not run a peer network or replicate a log across nodes.

## Implemented capabilities

| Component | Current behavior | Important boundary |
|---|---|---|
| Disk WAL | Length-framed records, CRC32 validation, append sync and incomplete-tail recovery | Local file; not a replicated log |
| Consensus | Role/term/vote transitions, RequestVote and AppendEntries validation, commit-index bookkeeping | No peer transport, election loop or quorum commit |
| Metadata store | Temporary-file replacement, file sync and directory sync | Local metadata persistence only |
| State machine | Explicit transitions and deterministic event replay | Not connected to a committed replicated log |
| Fencing | Mutex-protected monotonic epoch checks | In-memory; not a distributed lock |
| Lease lifecycle | Admission, activation, expiry, revocation and failure transitions | In-memory local state |
| Policy engine | Workload allowlist, digest-format validation, TTL bounds and egress allowlist | Local policy primitive, not an identity provider |
| Audit chain | Synchronized in-memory SHA-256-linked records and integrity verification | Not persistent, signed or externally anchored |
| Control plane | In-process policy, lease and audit coordination | Single-process workflow |
| Daemon and CLI | HTTP service, graceful shutdown and command-line client | No authentication; CLI depends on a reachable local daemon |

## Quick start

**Requirements:** Go 1.23+ or Docker with Compose v2.

Clone the repository:

```bash
git clone https://github.com/kunalnios44-ctrl/svarga-mesh-core.git
cd svarga-mesh-core
```

Run the daemon locally:

```bash
go run ./cmd/svargad
```

The default listener is `127.0.0.1:8080`. Check the process endpoints:

```bash
curl --fail http://127.0.0.1:8080/healthz
curl --fail http://127.0.0.1:8080/version
```

### Run with Docker Compose

```bash
docker compose up --build -d
curl --fail http://127.0.0.1:8080/healthz
docker compose down
```

### Run the published image

The API has no authentication or authorization layer. Keep the host port bound to loopback:

```bash
docker run --rm -p 127.0.0.1:8080:8080 ghcr.io/kunalnios44-ctrl/svarga-mesh-core:latest
```

Do not publish this API to public or untrusted networks.

## HTTP API

The daemon currently exposes these endpoints:

| Method | Endpoint | Purpose |
|---|---|---|
| GET | `/healthz` | Process-level liveness |
| GET | `/version` | Service version |
| POST | `/v1/policy/evaluate` | Evaluate a policy request |
| GET | `/v1/leases` | List in-memory leases |
| POST | `/v1/leases` | Evaluate and admit a lease |
| GET | `/v1/audit` | Read in-memory audit records |
| GET | `/v1/consensus/status` | Read local consensus state |

JSON request bodies are limited to 1 MiB and unknown fields are rejected. Lease TTL must be between 1 and 900 seconds.

Example policy request:

```json
{
  "lease_id": "lease-demo-001",
  "workload_id": "demo-worker",
  "artifact_digest": "sha256:REPLACE_WITH_64_HEX_CHARACTERS",
  "ttl_seconds": 300,
  "egress_targets": ["registry.example.com:443"]
}
```

Replace the digest placeholder with a valid 64-character hexadecimal SHA-256 digest before testing.

## CLI

Build the CLI:

```bash
go build -o ./bin/svargactl ./cmd/svargactl
```

Examples (with the daemon running):

```bash
./bin/svargactl version
./bin/svargactl --server http://127.0.0.1:8080 consensus status
./bin/svargactl --server http://127.0.0.1:8080 leases
./bin/svargactl --server http://127.0.0.1:8080 audit
cat request.json | ./bin/svargactl --server http://127.0.0.1:8080 policy evaluate
```

The server URL can also be set with `SVARGA_SERVER_URL`; the default is `http://127.0.0.1:8080`.

## Configuration

| Variable | Default | Purpose |
|---|---|---|
| `SVARGA_HTTP_ADDR` | `127.0.0.1:8080` | Daemon listen address |
| `SVARGA_NODE_ID` | `svargad-local` | Local consensus node identifier |
| `SVARGA_DATA_DIR` | `/var/lib/svarga` | Directory for local consensus metadata and WAL |
| `SVARGA_ALLOWED_WORKLOADS` | empty | Comma-separated workload allowlist |
| `SVARGA_ALLOWED_EGRESS` | empty | Comma-separated egress-target allowlist |
| `SVARGA_SERVER_URL` | `http://127.0.0.1:8080` | CLI daemon URL |

The Docker Compose file supplies demo allowlist defaults and publishes the daemon only on host loopback.

## Verification

Run from the repository root:

```bash
go mod tidy
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go build ./...
```

GitHub Actions defines functional tests, race detection, formatting and static checks, build/resource measurement, and a container publishing job. Check the [Actions history](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions) for a completed run tied to the exact commit under review. A workflow file or an older successful run does not prove that the latest commit passed.

## Security boundary

**The HTTP API currently has no authentication or authorization layer.** Loopback binding reduces network exposure but does not protect the API from other local processes or users. Do not publish it to public or untrusted networks until authentication, authorization and transport security are implemented and tested.

## Honest scope and non-goals

This repository contains useful local engineering primitives, not a finished distributed system. Current limitations include:

- No peer-to-peer transport, replicated log or authenticated node communication.
- No election timers, heartbeat orchestration or leader-change lifecycle.
- No quorum-based commit, replicated-log recovery, snapshots or cluster membership changes.
- Lease and audit state are in-memory and are not shared across daemon instances.
- Fencing epochs are local and are not enforced by an external protected resource.
- Health is process-level liveness, not application readiness or cluster health.

Do not use this project as a production consensus database or as the sole authority for critical writes. Distributed guarantees require the missing protocol, persistence, security and multi-node fault-testing work described in the architecture decisions.

## Engineering notes

- [Architecture notes](docs/ARCHITECTURE.md)
- [Proof of work and source map](docs/PROOF_OF_WORK.md)
- [Verification log](docs/VERIFICATION_LOG.md)
- [Architecture Decision Records (12 ADRs)](docs/adr/)
- [CI workflow](.github/workflows/ci.yml)

## AI assistance disclosure

AI assistance was used during parts of planning, review, debugging and documentation. Evaluate the implementation through source code, tests, commit history and CI evidence—not through documentation claims alone.

---

<div align="center">

**Built with Go. Designed with explicit boundaries.**

<sub>Svarga Mesh Core · Independent engineering project</sub>

</div>
