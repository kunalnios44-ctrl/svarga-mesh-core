# ADR-0010: In-Process Control-Plane Coordination

- Status: Accepted
- Date: 2026-12-12

## Context

The service needs to evaluate workload policy, admit and transition leases, and append audit outcomes. The current coordinator composes these operations inside one daemon process and protects its lease map and admission/transition sequences with a mutex. Policy evaluation is also exposed as a direct operation. The coordinator and its backing lease/audit state are not shared across daemon instances.

## Decision

Keep the current coordination boundary in `internal/controlplane` with explicit policy and audit dependencies.

- Serialize mutations to the local lease map and associated audit append through the coordinator mutex.
- Reject empty and duplicate lease IDs before creating a lease.
- Record allow/deny and transition outcomes in the audit chain.
- Return errors to callers; do not imply that a sequence spanning policy, lease state and audit is a database transaction.
- Treat the lease map and audit chain as volatile process memory.
- Do not infer cross-process locking, distributed idempotency, rollback or exactly-once effects.

The HTTP API may expose these local operations, but that does not change their persistence or trust boundary.

## Consequences

The local workflow is straightforward to test and does not require a broker or remote coordinator. A process crash loses lease and audit state, and multiple daemon instances can make independent decisions. Partial failures may leave a policy result or audit record without a corresponding durable transaction. Production use requires durable storage, explicit transaction/compensation semantics and shared concurrency control.

## Alternatives considered

- Introducing a remote coordinator immediately was rejected as premature for the local-first scope.
- Hiding dependencies in global state was rejected because it obscures ownership and test setup.
- Claiming atomic multi-step behavior without a transaction manager was rejected.

## Evidence and revisit

Implementation: `internal/controlplane/coordinator.go`; runtime wiring: `cmd/svargad/main.go`. Revisit when durable lease/audit storage, multi-instance coordination or transactional semantics are required.
