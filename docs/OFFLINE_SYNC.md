# Offline Sync & Operational Transform

## Problem

Users edit documents simultaneously. When a user goes offline and comes back, their local operations were made against a stale document version. Naively applying them would corrupt the document. We need a way to reconcile divergent edit histories into a single consistent state.

## Why OT Instead of Pure CRDT

We already use CRDTs for presence (cursor positions, typing indicators) — state that's small and merge-friendly. Document structure is different. A block-level CRDT (Yjs, Automerge) would give us automatic convergence but at significant cost:

- **Memory**: every character gets a unique ID, stored forever. For a document with thousands of edits, the metadata dwarfs the content.
- **Garbage collection**: tombstones accumulate. Cleaning them requires consensus about "minimum version seen by all peers" — hard in a system where users go offline for days.
- **Intention preservation**: CRDTs converge but don't necessarily preserve what the user *meant*. Two users inserting at the same position in a list get interleaved characters. OT can reason about intent per operation type.

OT trades automatic convergence for explicit transform rules. More work upfront, but the server stays in control of ordering, conflicts are surfaced explicitly, and the operation log is append-only without tombstone bloat.

## Operation Types

Four mutation types cover block-level editing:

| Type | Fields | Meaning |
|------|--------|---------|
| `insert_block` | BlockID, AfterID, Content | Create new block after the anchor |
| `delete_block` | BlockID | Remove block from document |
| `update_block` | BlockID, Content | Replace block content |
| `move_block` | BlockID, NewPosition | Reorder block in the list |

`BlockContent` carries the block type (paragraph, heading, list, code), text, and an optional metadata map for things like heading level or code language.

### Examples

```json
{"type": "insert_block", "block_id": "blk_a7f", "after_id": "blk_032", "content": {"type": "paragraph", "text": "New paragraph here"}, "user_id": "alice", "server_version": 3}

{"type": "update_block", "block_id": "blk_032", "content": {"type": "heading", "text": "Updated Title", "meta": {"level": 2}}, "user_id": "bob", "server_version": 3}

{"type": "delete_block", "block_id": "blk_old", "user_id": "alice", "server_version": 5}

{"type": "move_block", "block_id": "blk_032", "new_position": 0, "user_id": "bob", "server_version": 4}
```

## Transform Table

When two operations are concurrent (neither causally depends on the other), we transform them so both can be applied in either order with the same result.

`Transform(op1, op2) → (op1', op2')` such that `apply(op1) ∘ apply(op2') ≡ apply(op2) ∘ apply(op1')`

| op1 \ op2 | Insert | Delete | Update | Move |
|-----------|--------|--------|--------|------|
| **Insert** | Tie-break by user ID if same anchor | Pass through (engine handles tombstoned anchor) | No conflict | Pass through |
| **Delete** | (symmetric) | Both no-op if same block | Delete wins, update discarded | Delete wins, move discarded |
| **Update** | No conflict | Update discarded (block gone) | **CONFLICT** if same block | No conflict |
| **Move** | Pass through | Move discarded (block gone) | No conflict | Higher user ID wins if same block |

### Key decisions explained

**Insert vs Insert (same anchor)**: Both want to insert after the same block. We deterministically pick the lower user ID to go first, then adjust the loser's AfterID to point to the winner's new block. This avoids interleaving and gives a stable total order.

**Delete vs Update/Move**: Delete always wins. Updating or moving a deleted block is nonsensical. The losing operation gets its BlockID cleared (= no-op). We chose delete-wins over update-wins because it's simpler to reason about and matches user expectation — if someone deleted a block, they don't want it back with different text.

**Update vs Update (same block)**: This is the one true conflict. The engine can't pick a winner without losing information, so it returns `ErrConflict`. The caller creates a `ConflictMarker` that surfaces both versions to users for manual resolution. Both operations still apply — the UI shows a conflict banner.

**Move vs Move (same block)**: Higher user ID wins the position. The other move becomes a no-op. We chose user ID ordering over timestamp because clocks can't be trusted across clients. This is arbitrary but deterministic.

## Conflict Detection and Resolution

Conflicts only arise from concurrent `UpdateBlock` operations on the same block. Everything else has a deterministic winner.

When the engine detects a conflict:
1. Both operations are applied (last-write-wins at the storage level)
2. A `ConflictRecord` is returned in `ApplyResult.Conflicts`
3. The WebSocket layer broadcasts the conflict to connected clients
4. The UI shows both versions with an inline diff
5. Any user can resolve the conflict, which creates a new `UpdateBlock` operation

Conflicts are stored in the `conflict_markers` ScyllaDB table for audit trail.

## Operation Composition

Sequential operations by the same user can sometimes be merged:

| First | Second | Result |
|-------|--------|--------|
| Insert(B) | Update(B) | Insert(B) with updated content |
| Insert(B) | Delete(B) | No-op (cancel out) |
| Update(B) | Update(B) | Update(B) with second content |
| Update(B) | Delete(B) | Delete(B) |
| Move(B) | Move(B) | Move(B) with second position |

Composition reduces the number of operations sent on reconnect. If a user typed, deleted, and retyped a block while offline, we send one insert instead of three operations.

## Offline Merge: Worked Example

### Setup

Document has blocks `[H1, P1, P2]` at server version 5.

**Bob (online)** makes two edits:
- v6: `UpdateBlock(P1, "Bob's edit")`
- v7: `InsertBlock(P3, after=P2, "New paragraph")`

**Alice (offline since v5)** makes three edits:
- `InsertBlock(A1, after=H1, "Alice's block")`
- `UpdateBlock(A1, "Alice refined")`
- `DeleteBlock(P2)`

### Alice reconnects

Her operations are all based on `server_version=5`. The server has ops at v6 and v7.

**Op 1**: `InsertBlock(A1, after=H1)` vs history `[v6: Update(P1), v7: Insert(P3)]`
- Transform against v6 (Update P1): no conflict, different blocks → pass through
- Transform against v7 (Insert P3 after P2): different anchors → pass through
- Result: Insert(A1) applied as v8

**Op 2**: `UpdateBlock(A1, "Alice refined")` vs history `[v6, v7, v8]`
- v6 (Update P1): different blocks → pass
- v7 (Insert P3): no conflict → pass
- v8 (Insert A1): her own prior op, no conflict → pass
- Result: Update(A1) applied as v9

**Op 3**: `DeleteBlock(P2)` vs history `[v6, v7, v8, v9]`
- v6 (Update P1): different blocks → pass
- v7 (Insert P3 after P2): insert references deleted block as anchor, but insert passes through — engine will find nearest living predecessor at apply time
- v8, v9: different blocks → pass
- Result: Delete(P2) applied as v10

### Final state at v10
```
[H1, A1, P1, P3]
```
- A1 inserted after H1 (Alice's block, with refined text)
- P1 has Bob's edit
- P3 exists (was inserted after P2, but P2 was deleted — P3 is repositioned to where P2 was)
- P2 deleted

Both users see the same document. No data lost.

## Edge Cases

**Anchor block deleted**: When `InsertBlock` references an AfterID that's been deleted, the engine's apply step walks backward through the block list to find the nearest living predecessor. The insert is placed after that block instead.

**Double delete**: Two users delete the same block. Transform produces no-ops for both transformed versions — the block is already gone. Only one delete actually takes effect.

**Rapid offline edits**: Composition squashes redundant operations before sending. A user who types 50 characters one-by-one sends one update, not 50.

**Version gaps**: If the server can't find operations between the client's base version and current version (e.g., compaction), it returns `ErrVersionMissing`. The client must do a full document re-fetch.

**Clock skew**: We don't use wall-clock time for ordering. Vector clocks track causality, user ID breaks ties for concurrent ops. NTP drift is irrelevant.

## Storage

Operations are stored in `document_operations` table, clustered by `timeuuid` for time-series access. The server version is a monotonic counter per document, stored in the `documents` table.

The operation log is append-only. We never mutate or delete operations — this gives us full edit history and the ability to replay from any point.

## TODO

- Add text-level OT within blocks (character insert/delete) for real-time co-typing
- Implement undo as inverse operations with transform-against-history
