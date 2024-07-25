package crdt

import "time"

// CursorPos represents a cursor position within a document block.
type CursorPos struct {
	BlockID string `json:"block_id"`
	Offset  int    `json:"offset"`
}

// SelectionRange represents a text selection span. Nil means no selection.
type SelectionRange struct {
	Start CursorPos `json:"start"`
	End   CursorPos `json:"end"`
}

// PresenceState holds a user's real-time collaboration state.
type PresenceState struct {
	UserID    string
	Cursor    CursorPos
	Selection *SelectionRange
	Status    map[string]bool
	Typing    bool
	Clock     VectorClock
	UpdatedAt time.Time
}

func posLess(a, b CursorPos) bool {
	if a.BlockID != b.BlockID {
		return a.BlockID < b.BlockID
	}
	return a.Offset < b.Offset
}

func selLess(a, b *SelectionRange) bool {
	if a == nil && b == nil {
		return false
	}
	if a == nil {
		return true
	}
	if b == nil {
		return false
	}
	if a.Start != b.Start {
		return posLess(a.Start, b.Start)
	}
	return posLess(a.End, b.End)
}

// MergePresence combines two presence states into a convergent result.
//
// Every field uses a merge-safe operation so that commutativity, associativity,
// and idempotency hold unconditionally — no causal shortcut is taken, because
// merged clocks can create artificial dominance over a third state.
//
// Field strategies:
//   - Cursor/Selection: lexicographic max of position
//   - Status: set union (grow-only; application resets via fresh snapshots)
//   - Typing: logical OR (same reset model)
//   - Clock: element-wise max
//   - UpdatedAt: wall-clock max
func MergePresence(a, b PresenceState) PresenceState {
	merged := PresenceState{
		UserID: a.UserID,
		Clock:  a.Clock.Copy(),
	}
	merged.Clock.Merge(b.Clock)

	// Cursor and selection: lexicographic max.
	// max() is commutative and associative regardless of clock ordering.
	pickB := posLess(a.Cursor, b.Cursor) ||
		(a.Cursor == b.Cursor && selLess(a.Selection, b.Selection))
	if pickB {
		merged.Cursor = b.Cursor
		merged.Selection = b.Selection
	} else {
		merged.Cursor = a.Cursor
		merged.Selection = a.Selection
	}

	merged.Status = make(map[string]bool)
	for k, v := range a.Status {
		if v {
			merged.Status[k] = true
		}
	}
	for k, v := range b.Status {
		if v {
			merged.Status[k] = true
		}
	}

	merged.Typing = a.Typing || b.Typing

	merged.UpdatedAt = a.UpdatedAt
	if b.UpdatedAt.After(merged.UpdatedAt) {
		merged.UpdatedAt = b.UpdatedAt
	}

	return merged
}
