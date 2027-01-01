# ADR-0003: WAL Tail Recovery and Corruption Policy

- Status: Accepted
- Date: 2026-12-12

## Context

A process may stop while writing a record header or payload. Recovery must distinguish an incomplete final append from corruption in a complete record. Silently skipping damaged data can make later application state appear valid when an earlier command is missing.

## Decision

Recovery scans from offset zero and validates every record's header, maximum length and CRC32.

- A clean EOF at a record boundary ends recovery.
- An incomplete trailing header or payload is treated as an interrupted final append; truncate to the last fully validated record boundary.
- A complete record with an invalid checksum is corruption and returns an error. Do not truncate it automatically or continue beyond it.
- Enforce the 64 MiB record bound during recovery as well as append, preventing a damaged length field from driving unbounded allocation.
- Keep `ReadAll` strict: it reports malformed or incomplete content instead of silently returning a partial history.

Truncation is limited to an incomplete tail. It is not a general repair mechanism.

## Consequences

A crash during the final append can be recovered without exposing a partial record. A checksum mismatch in a complete record stops startup and requires an explicit operator decision. This favors integrity over automatic availability. The policy cannot prove that storage hardware honored prior flushes, nor can it reconstruct lost payload bytes.

## Alternatives considered

- Skipping a bad record was rejected because later records may depend on it.
- Truncating on every checksum failure was rejected because it could destroy evidence of earlier corruption.
- Speculative payload reconstruction was rejected because a generic WAL has no safe basis for inventing data.

## Evidence and revisit

Implementation: `internal/wal/disk_wal.go`; tests: `internal/wal/disk_wal_test.go`. Revisit if the format gains segments, explicit repair tooling, checksummed version headers or snapshots.
