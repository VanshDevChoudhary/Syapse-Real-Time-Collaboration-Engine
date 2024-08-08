# CRDT Presence Engine — Design Document

## The Problem

Real-time collaboration requires showing each user's cursor position, selection, and status to every other participant. The naive approach — last-write-wins based on wall-clock time — breaks in practice.

**Concrete failure scenario:**

Alice and Bob are editing the same document. Alice moves her cursor to block-3, offset 12 at 14:00:01.003. Bob moves his cursor to block-7, offset 0 at 14:00:01.001. Due to network latency, the server receives Bob's update first, then Alice's. A third participant, Carol, who is connected to a different server node, receives Alice's update first. Now Carol sees Alice at block-3 while the first server shows Bob at block-7 — the system has **diverged** with no mechanism to converge.

Wall-clock timestamps can't solve this because:
- Clocks drift between machines (even with NTP, jitter is common)
- Network delays are unpredictable
- There's no way to distinguish "concurrent" from "sequential" updates using timestamps alone

We need a **logical clock** system that tracks causality.

---

## Lamport Clocks

A Lamport clock is a single integer counter with two rules:

1. **Local event**: increment the counter
2. **Receive**: set counter to `max(local, received) + 1`

```
Alice:  [1] ---send---> [2]
                             Bob receives: max(0, 1) + 1 = [2]
Bob:    [0] ------------> [2] ---send---> [3]
                                              Alice receives: max(2, 3) + 1 = [4]
Alice:                                        [4]
```

**What Lamport clocks guarantee:** if event A causally precedes event B, then `clock(A) < clock(B)`.

**What they don't guarantee:** if `clock(A) < clock(B)`, we can't conclude A caused B. The events might be concurrent — Lamport clocks can't distinguish the two cases. For presence merging, we need that distinction.

---

## Vector Clocks

A vector clock assigns a counter **per node**. Instead of one integer, each node maintains a map of `{nodeID: counter}`.

Rules:
1. **Local event on node N**: increment `vc[N]`
2. **Receive**: element-wise max, then increment own entry

**Causality detection:**

Given vector clocks `A` and `B`:
- `A` happened-before `B` iff: ∀k, `A[k] ≤ B[k]` and ∃k where `A[k] < B[k]`
- `B` happened-before `A`: same check reversed
- **Concurrent**: neither happened-before the other

This is the key insight — vector clocks let us detect concurrency, which is exactly what we need for intelligent merging.

```
Alice: {a:1, b:0}  →  {a:2, b:0}
Bob:   {a:0, b:1}  →  {a:0, b:2}

Are {a:2, b:0} and {a:0, b:2} ordered?
  a: 2 > 0 (Alice ahead)
  b: 0 < 2 (Bob ahead)
  → Neither dominates → CONCURRENT
```

### Why not just use Lamport clocks with a tiebreaker?

You could pick the higher Lamport value and break ties by user ID. This works for some CRDTs (like LWW-Registers), but it silently discards concurrent updates. For presence state, we want to **merge** concurrent updates — union the status flags, OR the typing indicators — rather than picking one and dropping the other.

---

## Merge Function Specification

### Why no causal shortcut

The obvious optimization is: "if one clock dominates, return that state entirely." This is wrong for multi-way merges. When two concurrent states are merged, the resulting clock (element-wise max) can artificially dominate a third state's clock. The third state's information would be silently dropped — breaking associativity.

Example: states A, B, C are all pairwise concurrent. Merge(A,B) produces clock max(A,B) which may dominate C. Now Merge(Merge(A,B), C) returns the AB result and drops C. But Merge(A, Merge(B,C)) might keep information from C. The results differ — not associative.

### The merge

Every field uses an operation that is independently commutative, associative, and idempotent:

```
MergePresence(a, b PresenceState) → PresenceState:

  merged.Clock     = elementwise_max(a.Clock, b.Clock)
  merged.Cursor    = lexicographic_max(a.Cursor, b.Cursor)
  merged.Selection = from whichever state provided the winning cursor
  merged.Status    = a.Status ∪ b.Status       # set union
  merged.Typing    = a.Typing OR b.Typing
  merged.UpdatedAt = max(a.UpdatedAt, b.UpdatedAt)
  return merged
```

The cursor tiebreaker uses **lexicographic comparison** of `(BlockID, Offset)`. On equal cursors, selections are compared the same way. This is a deterministic total order, so `max()` is commutative and associative by construction.

**Tradeoff:** status flags and typing are grow-only within a merge chain. A user going from "typing" to "not typing" won't be reflected through merge alone — the application layer sends fresh state snapshots that reset the accumulated merge state. In practice this is fine because presence snapshots are sent every few seconds.

---

## Worked Examples

### Example 1: Sequential updates

Alice sends cursor update, then sends another one.

```
State A: Clock={alice:1}  Cursor={blk-1, offset:5}  Typing=false
State B: Clock={alice:2}  Cursor={blk-1, offset:12} Typing=true

Merge:
  Clock  = {alice:2}              (max)
  Cursor = {blk-1, offset:12}    (blk-1 == blk-1, 12 > 5)
  Typing = false OR true = true

→ Cursor={blk-1, offset:12}, Typing=true
```

### Example 2: Concurrent updates from different blocks

Alice and Bob both update presence independently.

```
State A: Clock={alice:3, bob:1}  Cursor={blk-a, 2}  Status={online}  Typing=false
State B: Clock={alice:1, bob:5}  Cursor={blk-b, 15} Status={focused} Typing=true

Neither clock dominates:
  alice: 3 > 1 (A ahead)
  bob:   1 < 5 (B ahead)
  → Concurrent

Merge:
  Clock  = {alice:3, bob:5}            (element-wise max)
  Cursor = {blk-b, 15}                (blk-b > blk-a lexicographically)
  Status = {online:true, focused:true}  (union)
  Typing = true                         (false OR true)

Result: Cursor from B (lexicographically greater), both status flags preserved.
```

### Example 3: Three-way merge showing associativity

```
State A: Clock={x:3, y:1}  Cursor={b1, 0}   Status={x:true}
State B: Clock={x:1, y:3}  Cursor={b2, 5}   Status={y:true}
State C: Clock={x:2, z:2}  Cursor={b3, 10}  Status={z:true}

Path 1: Merge(Merge(A, B), C)
  Merge(A,B): Clock={x:3,y:3}  Cursor={b2,5}  Status={x,y}
  Merge(AB,C): Clock={x:3,y:3,z:2}  Cursor={b3,10}  Status={x,y,z}

Path 2: Merge(A, Merge(B, C))
  Merge(B,C): Clock={x:2,y:3,z:2}  Cursor={b3,10}  Status={y,z}
  Merge(A,BC): Clock={x:3,y:3,z:2}  Cursor={b3,10}  Status={x,y,z}

Both paths → same result. Associativity holds.
```

---

## Correctness: CmRDt Convergence Properties

A commutative replicated data type (CmRDt) converges if its merge operation satisfies three properties. Our implementation satisfies all three because every field uses an independently correct operation:

### Commutativity: `Merge(a, b) = Merge(b, a)`

Each field operation is commutative:
- `max(clock)`: element-wise max is commutative
- `max(cursor)`: lexicographic max is commutative
- `union(status)`: set union is commutative
- `OR(typing)`: logical OR is commutative
- `max(updatedAt)`: max is commutative

### Associativity: `Merge(Merge(a, b), c) = Merge(a, Merge(b, c))`

Each field operation is associative:
- `max(max(a,b), c) = max(a, max(b,c))` for clock, cursor, updatedAt
- `union(union(a,b), c) = union(a, union(b,c))` for status
- `(a||b)||c = a||(b||c)` for typing

No causal shortcut is used, so field operations compose independently.

### Idempotency: `Merge(a, a) = a`

- `max(x, x) = x` for clock, cursor, updatedAt
- `union(s, s) = s` for status
- `x || x = x` for typing

These three properties guarantee that regardless of message ordering, network partitions, or duplicated messages, all nodes will converge to the same state.

---

## How to Read the Code

| File | What's in it |
|------|-------------|
| `internal/crdt/clock.go` | `LamportClock` — single-counter logical clock. `VectorClock` — map-based causal clock with `HappenedBefore`, `Concurrent`, `Merge`, `Sum`, `Copy`. |
| `internal/crdt/presence.go` | `PresenceState` struct, `CursorPos`, `SelectionRange`. `MergePresence` — the core merge function. `posLess`, `selLess` — total order helpers for cursor/selection. |
| `internal/crdt/clock_test.go` | Table-driven tests for both clock types: increment, merge, happened-before, concurrent detection. |
| `internal/crdt/presence_test.go` | Table-driven tests for merge scenarios. Property-based fuzz tests verifying commutativity, associativity, and idempotency over 10,000 random state pairs. |

Start with `clock.go` to understand the primitives, then read `MergePresence` in `presence.go` — it's ~30 lines and directly maps to the pseudocode above.
