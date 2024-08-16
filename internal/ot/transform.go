package ot

// Transform takes two concurrent operations and returns transformed versions
// such that apply(op1) then apply(op2') yields the same state as
// apply(op2) then apply(op1'). This is the TP1 property.
//
// Returns ErrConflict when both ops update the same block — caller
// should create a ConflictRecord in that case.
func Transform(op1, op2 Operation) (op1Prime, op2Prime Operation, err error) {
	op1Prime = copyOp(op1)
	op2Prime = copyOp(op2)

	switch op1.Type {
	case InsertBlock:
		switch op2.Type {
		case InsertBlock:
			return transformInsertInsert(op1, op2)
		case DeleteBlock:
			return transformInsertDelete(op1, op2)
		case UpdateBlock:
			return op1Prime, op2Prime, nil
		case MoveBlock:
			return transformInsertMove(op1, op2)
		}
	case DeleteBlock:
		switch op2.Type {
		case InsertBlock:
			p2, p1, e := transformInsertDelete(op2, op1)
			return p1, p2, e
		case DeleteBlock:
			return transformDeleteDelete(op1, op2)
		case UpdateBlock:
			return transformDeleteUpdate(op1, op2)
		case MoveBlock:
			return transformDeleteMove(op1, op2)
		}
	case UpdateBlock:
		switch op2.Type {
		case InsertBlock:
			return op1Prime, op2Prime, nil
		case DeleteBlock:
			p2, p1, e := transformDeleteUpdate(op2, op1)
			return p1, p2, e
		case UpdateBlock:
			return transformUpdateUpdate(op1, op2)
		case MoveBlock:
			return op1Prime, op2Prime, nil
		}
	case MoveBlock:
		switch op2.Type {
		case InsertBlock:
			p2, p1, e := transformInsertMove(op2, op1)
			return p1, p2, e
		case DeleteBlock:
			p2, p1, e := transformDeleteMove(op2, op1)
			return p1, p2, e
		case UpdateBlock:
			return op1Prime, op2Prime, nil
		case MoveBlock:
			return transformMoveMove(op1, op2)
		}
	}

	return op1Prime, op2Prime, ErrUnknownOpType
}

// Insert vs Insert: if both insert after the same block, break the tie
// using user ID ordering so the result is deterministic.
func transformInsertInsert(op1, op2 Operation) (Operation, Operation, error) {
	p1, p2 := copyOp(op1), copyOp(op2)

	if op1.AfterID == op2.AfterID {
		// Deterministic tie-break: lower user ID goes first.
		// The "losing" insert adjusts its AfterID to follow the winner.
		if op1.UserID < op2.UserID {
			// op1 inserts first, op2 should now insert after op1's new block
			p2.AfterID = op1.BlockID
		} else if op1.UserID > op2.UserID {
			p1.AfterID = op2.BlockID
		}
		// Equal user IDs with same AfterID: both keep position (idempotent)
	}

	return p1, p2, nil
}

// Insert vs Delete: if the insert references the deleted block as anchor,
// promote the insert to use the deleted block's predecessor. Since we
// don't track predecessors in the operation itself, we keep the AfterID —
// the engine's apply step handles tombstoned anchors by finding the
// nearest living predecessor.
func transformInsertDelete(ins, del Operation) (Operation, Operation, error) {
	return copyOp(ins), copyOp(del), nil
}

// Insert vs Move: if the insert targets the same position neighborhood,
// we let both go through — move shifts a block, insert adds a new one.
// Position adjustment happens at apply time using the ordered block list.
func transformInsertMove(ins, mov Operation) (Operation, Operation, error) {
	return copyOp(ins), copyOp(mov), nil
}

// Delete vs Delete: both deleting the same block is a no-op for the second.
func transformDeleteDelete(op1, op2 Operation) (Operation, Operation, error) {
	p1, p2 := copyOp(op1), copyOp(op2)

	if op1.BlockID == op2.BlockID {
		// Both delete the same block. Mark both as already applied
		// by clearing their block IDs — the engine treats empty BlockID
		// as a no-op.
		p1.BlockID = ""
		p2.BlockID = ""
	}

	return p1, p2, nil
}

// Delete vs Update: delete wins. The update is discarded because
// there's nothing left to update.
func transformDeleteUpdate(del, upd Operation) (Operation, Operation, error) {
	p1, p2 := copyOp(del), copyOp(upd)

	if del.BlockID == upd.BlockID {
		p2.BlockID = ""
	}

	return p1, p2, nil
}

// Delete vs Move: delete wins. Can't move a deleted block.
func transformDeleteMove(del, mov Operation) (Operation, Operation, error) {
	p1, p2 := copyOp(del), copyOp(mov)

	if del.BlockID == mov.BlockID {
		p2.BlockID = ""
	}

	return p1, p2, nil
}

// Update vs Update on the same block: this is a real conflict.
// Return ErrConflict so the engine can create a ConflictRecord.
func transformUpdateUpdate(op1, op2 Operation) (Operation, Operation, error) {
	if op1.BlockID == op2.BlockID {
		return copyOp(op1), copyOp(op2), ErrConflict
	}
	return copyOp(op1), copyOp(op2), nil
}

// Move vs Move on the same block: higher user ID wins the position.
func transformMoveMove(op1, op2 Operation) (Operation, Operation, error) {
	p1, p2 := copyOp(op1), copyOp(op2)

	if op1.BlockID == op2.BlockID {
		if op1.UserID > op2.UserID {
			p2.BlockID = ""
		} else if op1.UserID < op2.UserID {
			p1.BlockID = ""
		}
		// Same user, same block: keep both (idempotent, same intent)
	}

	return p1, p2, nil
}

func copyOp(op Operation) Operation {
	cp := op
	if op.VectorClock != nil {
		cp.VectorClock = op.VectorClock.Copy()
	}
	if op.Content.Meta != nil {
		cp.Content.Meta = make(map[string]interface{}, len(op.Content.Meta))
		for k, v := range op.Content.Meta {
			cp.Content.Meta[k] = v
		}
	}
	return cp
}
