# ADR-0002: Append-Only Framed Write-Ahead Log

- Status: Accepted
- Date: 2026-12-12

## Context

A local durable log needs unambiguous record boundaries and a way to detect damaged payloads. A crash can interrupt either header or payload writes. The current WAL uses an eight-byte header: a big-endian 32-bit payload length followed by a big-endian CRC32 checksum. The maximum payload is 64 MiB.

## Decision

Use an append-only framed file for local WAL persistence.

- Serialize append, read and close operations with the WAL mutex.
- Reject payloads above the configured maximum before allocation or write.
- Encode length and CRC32 before the payload.
- Treat an append as successful only when the complete write and file `Sync` succeed.
- Return short-write and filesystem errors to the caller; never acknowledge an incomplete or unsynced append as successful.
- Open the file with owner-only permissions (0600), subject to the existing file's permissions and platform semantics.

A successful sync is the API's local durability boundary. It is not a guarantee against every filesystem, device, controller or hardware failure.

## Consequences

Sequential scanning and checksum verification are straightforward, and append avoids in-place record mutation. The format does not provide segmentation, compaction, retention, multi-process writer coordination or replication. If a write or sync returns an error, callers must treat the outcome as uncertain and recover by reopening and validating the WAL rather than assuming that no bytes reached storage.

## Alternatives considered

- Unframed bytes were rejected because recovery cannot reliably locate records.
- In-place record updates were rejected because they complicate crash consistency.
- A database dependency was deferred because this component has a deliberately narrow local-log responsibility.

## Evidence and revisit

Implementation: `internal/wal/disk_wal.go`; tests: `internal/wal/disk_wal_test.go`. Revisit before introducing concurrent processes, log rotation, compaction, checksummed format versioning or network replication.
