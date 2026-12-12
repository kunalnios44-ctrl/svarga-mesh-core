# ADR-0003: WAL Crash Recovery and Corruption Handling

- Status: Accepted
- Date: 2026-12-12

## Context

A process can stop between writing a record header and its payload, or while writing the payload. A later open must distinguish an incomplete final record from corruption in data that was previously written. Silently accepting arbitrary checksum failures could turn damaged bytes into apparently valid application state.

## Decision

During recovery, scan records in order and validate framing, declared length and checksum. Treat an incomplete trailing record as an interrupted append and truncate the file back to the last complete record boundary. Treat checksum or structural corruption in a complete record as an error; do not silently skip it or continue from an uncertain offset.

Keep the maximum record length check in the recovery path as well as the append path, so a damaged header cannot cause unbounded allocation.

## Consequences

A crash during the final append can be recovered without exposing a partial record. Corruption of a complete record is surfaced to the caller and requires an explicit operator or repair decision. This conservative behavior favors integrity over automatic availability.

Recovery does not prove that the containing filesystem or storage device has honored every durability guarantee. Backups and higher-level recovery procedures remain necessary for important data.

## Alternatives considered

- Skipping a bad record and continuing was rejected because subsequent state may depend on the missing record.
- Truncating at every checksum failure was rejected because it could erase evidence of corruption in an earlier complete record.
- Attempting speculative payload reconstruction was rejected as unsafe for a generic WAL.

## Evidence and revisit

The recovery and validation logic is in `internal/wal/disk_wal.go`; tests cover tail recovery and checksum handling. Revisit if WAL segmentation or an explicit repair tool is introduced.
