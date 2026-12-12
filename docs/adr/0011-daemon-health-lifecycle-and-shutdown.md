# ADR-0011: Daemon Health, Lifecycle and Graceful Shutdown

- Status: Accepted
- Date: 2026-12-12

## Context

A daemon needs a predictable startup and shutdown path, and operators need a lightweight way to determine whether its HTTP process is responding. The current `svargad` command exposes `/healthz` and `/version`, defaults to a loopback listener and handles shutdown through the process lifecycle.

A successful health response is not the same as proof that every dependency is ready or that a cluster has quorum.

## Decision

Keep health and version endpoints small and explicit. Bind to loopback by default to avoid unintentionally exposing an administrative surface on all interfaces. Use graceful HTTP server shutdown when the process receives its shutdown signal, and allow shutdown errors to be observed.

Describe `/healthz` as process-level health only. Do not use it as a readiness or cluster-health assertion until dependency checks and their semantics are implemented.

## Consequences

Local development and diagnostics have a simple entry point, and the default bind address limits accidental network exposure. Deployments that need remote access must deliberately configure the listener and provide appropriate network controls. A future readiness endpoint should report the actual dependencies required to serve work.

## Alternatives considered

- Binding to all interfaces by default was rejected because it expands exposure unexpectedly.
- Treating process liveness as dependency readiness was rejected because it can mislead orchestration.
- Immediate process exit without server shutdown was rejected because active requests may be interrupted unnecessarily.

## Evidence and revisit

See `cmd/svargad/main.go`. Revisit when background workers, durable stores or cluster dependencies participate in startup and shutdown.
