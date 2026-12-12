# ADR-0009: Hash-Chained Audit Integrity and Verification

- Status: Accepted
- Date: 2026-12-12

## Context

An audit sequence should make accidental or unauthorized modification detectable. A plain list of events does not reveal whether an earlier entry has been changed or removed. The current audit package links entries with SHA-256 hashes so each entry depends on the preceding chain value.

The current chain is held in memory; it is not a durable or independently anchored audit store.

## Decision

Compute each audit entry's integrity value from its defined content and the previous entry's hash. The first entry uses the defined initial chain value. Verification walks the sequence and recomputes the links, reporting a mismatch rather than accepting a broken chain.

Treat the chain as tamper-evidence within the data currently available to the process. Do not claim that it prevents an attacker with control of the process or storage from rewriting the entire chain, and do not claim persistence across restart.

## Consequences

Mutation or reordering within a retained chain can be detected by verification. Because entries are in memory, process termination loses the current audit history unless another layer persists it. Stronger guarantees would require durable append-only storage, access controls and an externally protected checkpoint or signature.

## Alternatives considered

- Unlinked event records were rejected because earlier modifications are not detectable by chain verification.
- Calling a hash chain immutable was rejected because hashes alone do not prevent a privileged rewrite.
- Adding signing keys and external anchoring was deferred because key lifecycle and durable storage are not yet present.

## Evidence and revisit

See `internal/audit/log.go` and tests. Revisit when audit events are persisted and chain checkpoints are protected independently of the process.
