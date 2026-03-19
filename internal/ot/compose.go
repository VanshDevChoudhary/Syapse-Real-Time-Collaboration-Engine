package ot

import "github.com/VanshDevChoudhary/synapse/internal/crdt"

// Compose merges two sequential operations by the same user into one
// where possible. Returns the composed operation and true if composition
// succeeded, or the original first op and false if the ops can't be merged.
func Compose(first, second Operation) (Operation, bool) {
	if first.UserID != second.UserID {
		return first, false
	}

	switch {
	// Insert then Update on the inserted block → single Insert with updated content
	case first.Type == InsertBlock && second.Type == UpdateBlock && second.BlockID == first.BlockID:
		composed := copyOp(first)
		composed.Content = second.Content
		composed.VectorClock = mergedClock(first, second)
		return composed, true

	// Insert then Delete of the same block → ops cancel out (no-op)
	case first.Type == InsertBlock && second.Type == DeleteBlock && second.BlockID == first.BlockID:
		noop := copyOp(first)
		noop.BlockID = ""
		noop.Type = DeleteBlock
		noop.VectorClock = mergedClock(first, second)
		return noop, true

	// Update then Update on same block → keep second content
	case first.Type == UpdateBlock && second.Type == UpdateBlock && first.BlockID == second.BlockID:
		composed := copyOp(second)
		composed.VectorClock = mergedClock(first, second)
		return composed, true

	// Move then Move of same block → keep second position
	case first.Type == MoveBlock && second.Type == MoveBlock && first.BlockID == second.BlockID:
		composed := copyOp(second)
		composed.VectorClock = mergedClock(first, second)
		return composed, true

	// Update then Delete of same block → just Delete
	case first.Type == UpdateBlock && second.Type == DeleteBlock && first.BlockID == second.BlockID:
		composed := copyOp(second)
		composed.VectorClock = mergedClock(first, second)
		return composed, true

	default:
		return first, false
	}
}

func mergedClock(a, b Operation) crdt.VectorClock {
	if a.VectorClock == nil {
		if b.VectorClock == nil {
			return nil
		}
		return b.VectorClock.Copy()
	}
	c := a.VectorClock.Copy()
	if b.VectorClock != nil {
		c.Merge(b.VectorClock)
	}
	return c
}
