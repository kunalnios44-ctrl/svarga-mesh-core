# Svarga Mesh Core

**Go · Control Plane · Distributed Systems Foundations**

[![CI](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/kunalnios44-ctrl/svarga-mesh-core/actions/workflows/ci.yml)
[![Go](https://img.shields.io/badge/Go-1.23-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![License](https://img.shields.io/badge/License-Proprietary-red.svg)](LICENSE)

Svarga Mesh Core is proprietary Go control-plane software providing local policy evaluation, lease admission, an in-memory audit chain, and consensus status APIs. It is an inspectable engineering foundation; implementation boundaries and verification evidence are documented explicitly.

## Quickstart

```sh
docker compose up --build -d
```

```sh
curl --fail http://localhost:8080/healthz
```

```sh
curl --fail --request POST http://localhost:8080/v1/leases \
  --header 'Content-Type: application/json' \
  --data '{"lease_id":"demo-001","workload_id":"demo-worker","artifact_digest":"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef","ttl_seconds":300,"egress_targets":["registry.example.com:443"]}'
```

The Compose configuration enables the demo workload and egress target shown in the request. Override these defaults with `SVARGA_ALLOWED_WORKLOADS`, `SVARGA_ALLOWED_EGRESS`, and `SVARGA_PORT`.

## Security notice

The HTTP API currently has **no authentication or authorization layer**. Docker Compose publishes the daemon only on the host loopback interface by default; this limits remote network exposure but does not authenticate requests. Do not publish this API to public or untrusted networks until appropriate authentication, authorization, and transport security are implemented. A loopback binding is an exposure mitigation, not a substitute for those controls.

## API

| Endpoint | Method | Purpose |
|---|---|---|
| `/healthz` | GET | Process health |
| `/version` | GET | Daemon version |
| `/v1/consensus/status` | GET | Local consensus node status |
| `/v1/leases` | GET | List admitted leases |
| `/v1/leases` | POST | Evaluate policy and admit a lease |
| `/v1/audit` | GET | Read in-memory audit records |
| `/v1/policy/evaluate` | POST | Evaluate a policy request without admitting a lease |

All API responses use JSON. Request bodies are limited to 1 MiB and reject unknown JSON fields. Lease TTL is limited to 1–900 seconds.

## Control CLI

Build the CLI with Go:

```sh
go build -o bin/svargactl ./cmd/svargactl
```

Query the running daemon:

```sh
./bin/svargactl --server http://localhost:8080 consensus status
./bin/svargactl --server http://localhost:8080 leases
./bin/svargactl --server http://localhost:8080 audit
```

Evaluate a policy request by passing JSON on standard input:

```sh
printf '%s' '{"lease_id":"policy-001","workload_id":"demo-worker","artifact_digest":"0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef","ttl_seconds":60,"egress_targets":["registry.example.com:443"]}' | ./bin/svargactl --server http://localhost:8080 policy evaluate
```

Set `SVARGA_SERVER_URL` to configure the daemon URL without repeating `--server`. The default is `http://127.0.0.1:8080`.

## Implementation scope

| Component | Current behaviour |
|---|---|
| Policy engine | Workload and egress allowlists, SHA-256 digest validation, TTL bounds, ephemeral capability tokens |
| Lease coordinator | In-process lease admission, duplicate-ID protection, lease listing and lifecycle transitions |
| Audit | In-memory SHA-256-linked records with integrity verification |
| Consensus | Raft role/term/vote status and local RequestVote/AppendEntries foundations |
| WAL | Append-only local disk records, CRC32 validation, sync and incomplete-tail recovery |
| HTTP daemon | Health/version, policy, lease, audit and consensus endpoints; graceful shutdown |
| CLI | Live HTTP queries for consensus status, leases and audit; policy evaluation over stdin |

## Architecture and limitations

The current daemon runs a single local control-plane instance. Lease state and audit records are held in memory and are not restored after process restart. The WAL is a local durability primitive and is not yet wired as a replicated Raft log. Consensus status is local; this release does not claim peer replication, quorum-backed commits, multi-node availability, or production cluster orchestration.

The project separates consensus, coordination, policy, lease, audit, fencing, state-machine and WAL responsibilities into focused Go packages. See [Architecture](docs/ARCHITECTURE.md), [Proof of Work](docs/PROOF_OF_WORK.md), and [Verification Log](docs/VERIFICATION_LOG.md) for design details and implementation evidence.

## Build and verify

Requires Go 1.23 or newer and Docker Compose v2.

```sh
gofmt -l $(git ls-files -- '*.go')
go test -count=1 ./...
go test -race -count=1 ./...
go vet ./...
go build ./...
```

The GitHub Actions workflow runs functional tests, race detection, formatting, static analysis, build/resource checks, and a multi-platform GHCR image build/publish on eligible pushes to `main`.

## Container image

The CI workflow publishes the daemon image to GitHub Container Registry:

```sh
docker pull ghcr.io/kunalnios44-ctrl/svarga-mesh-core:latest
docker run --rm -p 127.0.0.1:8080:8080 ghcr.io/kunalnios44-ctrl/svarga-mesh-core:latest
```

The published image uses a minimal non-root runtime image. Compose builds from the repository Dockerfile. The API authentication warning above applies to this image as well.

## Repository layout

```text
.
├── .github/workflows/ci.yml
├── cmd/
│   ├── svargactl/
│   └── svargad/
├── internal/
│   ├── audit/
│   ├── consensus/
│   ├── controlplane/
│   ├── fencing/
│   ├── lease/
│   ├── policy/
│   ├── statemachine/
│   └── wal/
├── docs/
├── assets/
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── LICENSE
```

## Commercial license

Svarga Mesh Core is proprietary software. No permission to copy, modify, redistribute, sublicense, or commercially deploy the proprietary materials is granted by public repository access. Commercial use requires a separate written license agreement from the copyright holder. See [LICENSE](LICENSE) for the license terms.

Third-party dependencies and materials remain subject to their own licenses. This notice does not retroactively revoke rights already granted under any prior license for previously distributed versions.
