# ADR-0009: Hash-Chained Audit Records and Verification Scope

- Status: Accepted
- Date: 2026-12-12

## Context

An ordinary event list does not reveal whether a retained earlier entry has been changed or reordered. The audit package computes SHA-256 entry hashes that include record fields and the preceding hash. Appends and reads are synchronized, but the current record sequence is held in memory.

## Decision

For each record, hash the canonical ordered fields: index, UTC timestamp, lease ID, action, outcome and previous hash. Use the fixed `GENESIS` value for the first record. Verification must check sequential indices, previous-hash linkage and recomputed entry hashes. A mismatch returns an integrity error; never silently accept a broken chain.

Describe this as tamper-evidence for the records currently retained by the process. Do not call the chain immutable, durable, signed or independently anchored.

## Consequences

Mutation or reordering within the retained sequence is detectable by verification. Process termination loses the in-memory history. An actor able to rewrite all records and recompute all hashes can replace the chain, so stronger audit guarantees require durable append-only storage, restricted write access and an independently protected checkpoint or signature.

The HTTP audit endpoint exposes the current in-memory records; it is not a persistent compliance archive.

## Alternatives considered

- Unlinked events were rejected because earlier changes would not be detectable through chain verification.
- Calling a hash chain immutable was rejected because hashes do not prevent a privileged rewrite.
- Signing and external anchoring were deferred until key management and durable storage are designed.

## Evidence and revisit

Implementation: `internal/audit/log.go`; integration: `internal/controlplane/coordinator.go` and `cmd/svargad/main.go`. Revisit when audit persistence, retention, key custody or external checkpoints are implemented.
