# ADR-0005: Atomic Replacement and Durable Consensus Metadata

- Status: Accepted
- Date: 2026-12-12

## Context

A term and vote must survive process restart before they can safely participate in a future distributed consensus implementation. Truncating the destination file in place risks destroying the previous value if a process stops during serialization or write. File-content synchronization alone does not necessarily make a rename durable across power loss.

## Decision

Persist metadata by writing a replacement file in the destination directory:

1. Marshal the complete metadata value before touching the current file.
2. Create a temporary file in the same directory.
3. Set owner-only permissions (0600).
4. Write all bytes, call file `Sync`, then close and check the close error.
5. Rename the temporary file over the destination.
6. Open and `Sync` the containing directory, then close it and surface errors.

The caller must treat any returned error as a failed persistence operation and must not publish the corresponding in-memory term/vote transition. The store exposes explicit `Load` and `Save`; node construction restores metadata before serving requests.

## Consequences

Same-directory replacement avoids cross-filesystem rename behavior and preserves the old file until replacement. File sync plus directory sync strengthens crash durability on filesystems that honor these operations. Platform and filesystem guarantees still vary; this is not a transaction spanning metadata and WAL, nor a claim of protection against hardware failure or malicious storage modification.

## Alternatives considered

- Truncating and rewriting the destination was rejected because interruption can destroy the prior value.
- Creating the temporary file elsewhere was rejected because rename may not be atomic across filesystems.
- Claiming consensus durability without startup integration was rejected; the storage-backed constructor is the required restoration path.

## Evidence and revisit

Implementation: `internal/consensus/meta_store.go`; integration: `NewRaftNodeWithMetaStore` and `NewRaftNodeWithStorage` in `raft_node.go`. Revisit if metadata schema versioning, cross-platform directory-sync handling or atomic metadata/WAL transactions are introduced.
