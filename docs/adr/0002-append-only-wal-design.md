# ADR-0002: Append-Only Write-Ahead Log (WAL) Design

- Status: Accepted
- Date: 2026-12-12

## Context

A local stateful component needs an ordered record stream that can be reopened after process exit. A raw byte stream does not provide enough framing to distinguish complete records from a partial tail after a crash. The current disk WAL uses a fixed-size header containing record length and CRC32, places a bound on record size, serializes access with a mutex and synchronizes appended data.

## Decision

Use an append-only, framed WAL for the current local persistence boundary. Each record is preceded by its encoded length and checksum. Reject records larger than the implementation's configured maximum (currently 64 MiB). Serialize append and read/recovery operations so concurrent callers cannot interleave record framing.

An append is considered successful only after the write and requested sync operation complete without error. Callers must propagate failures rather than treating a partially written record as committed.

## Consequences

Length framing permits sequential scanning and checksum validation. Append-only writes simplify the on-disk model and avoid in-place record mutation. The trade-off is that compaction, segment rotation, retention and multi-process file locking are not supplied by this decision.

The WAL is a local durability primitive; it is not, by itself, a replicated log or a consensus protocol.

## Alternatives considered

- Unframed records were rejected because recovery cannot reliably find record boundaries.
- In-place updates were rejected because they complicate crash recovery.
- A database dependency was not introduced for this narrowly scoped log primitive.

## Evidence and revisit

The implementation is in `internal/wal/disk_wal.go`, with tests in the WAL package. Revisit before adding log compaction, multi-process writers or a network replication layer.
