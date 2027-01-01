# ADR-0011: Daemon HTTP Boundary, Health Semantics and Shutdown

- Status: Accepted
- Date: 2026-12-12

## Context

The daemon provides HTTP endpoints for process health, version, local policy evaluation, leases, audit records and local consensus status. It defaults to `127.0.0.1:8080`, limits request bodies to 1 MiB, rejects unknown JSON fields and uses a read-header timeout. The API currently has no authentication or authorization layer. The runtime restores local consensus metadata and WAL state at startup; lease and audit state remain in memory.

## Decision

Keep the HTTP boundary explicit and conservative.

- Bind to loopback by default; remote binding must be an intentional configuration change.
- Enforce method, JSON shape and request-size checks at the handler boundary.
- Keep `/healthz` as process-level liveness only; it does not assert dependency readiness or cluster quorum.
- Keep `/version` informational and `/v1/consensus/status` diagnostic for the local node.
- Use signal-aware graceful HTTP shutdown with a bounded timeout, then close the WAL and report close failures.
- Treat the API as unauthenticated local development functionality. Do not expose it to public or untrusted networks.

## Consequences

The daemon has a predictable local operator interface and bounded request parsing. A successful health response does not prove that all application operations are ready. Changing the bind address expands the attack surface and must be paired with authentication, authorization, transport security and network controls. Restart restores consensus metadata/log state but does not restore in-memory leases or audit records.

## Alternatives considered

- Binding to all interfaces by default was rejected because it unintentionally exposes an unauthenticated API.
- Treating process liveness as dependency readiness was rejected because it can mislead orchestration.
- Immediate exit without graceful shutdown was rejected because active requests and WAL closure could be interrupted.

## Evidence and revisit

Implementation: `cmd/svargad/main.go`; runtime: `newRuntime`, `runHTTPServer` and `runtimeState.Close`. Revisit when authentication, readiness checks, background workers or remote management are implemented.
