# ADR-0005: Durable Consensus Metadata Persistence

- Status: Accepted
- Date: 2026-12-12

## Context

Consensus metadata such as a term and a vote must survive process restart if it is to participate in a future persistent Raft implementation. Replacing a metadata file in place risks leaving a truncated or partially written document after interruption. The current metadata store serializes JSON to a temporary file, applies restrictive file permissions, writes and syncs it, closes it and renames it into place.

## Decision

Use replacement rather than in-place overwrite for the current metadata file. Write the complete encoded value to a temporary file in the target directory, set permissions to owner-only (0600), sync and close the file, then rename it over the target. Surface every filesystem error to the caller.

This mechanism is a persistence building block. It is not yet an integrated guarantee for `RaftNode`: callers must explicitly load and save metadata, and the current implementation does not include a directory fsync after rename.

## Consequences

A failed write is less likely to destroy the previous metadata file, and the file is not exposed with broad default permissions. Without directory synchronization, rename durability across sudden power loss can still depend on filesystem behavior. The store also does not create a complete transaction spanning metadata and WAL updates.

## Alternatives considered

- Truncating and rewriting the destination was rejected because interruption can destroy the previous value.
- Writing the temporary file in another filesystem was rejected because rename may not be atomic across filesystems.
- Claiming crash-proof consensus persistence was rejected because integration and directory durability are incomplete.

## Evidence and revisit

See `internal/consensus/meta_store.go`. Revisit when the store is wired into node startup and term/vote updates, and when directory synchronization and crash-restart tests are added.
