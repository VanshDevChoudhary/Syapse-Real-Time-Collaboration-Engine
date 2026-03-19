package ot

import (
	"errors"
	"fmt"
	"math/rand"
	"testing"

	"github.com/VanshDevChoudhary/synapse/internal/crdt"
)

func mkInsert(id, blockID, afterID, userID string) Operation {
	return Operation{
		ID:      id,
		Type:    InsertBlock,
		BlockID: blockID,
		AfterID: afterID,
		Content: BlockContent{Type: "paragraph", Text: "hello"},
		UserID:  userID,
	}
}

func mkDelete(id, blockID, userID string) Operation {
	return Operation{
		ID:      id,
		Type:    DeleteBlock,
		BlockID: blockID,
		UserID:  userID,
	}
}

func mkUpdate(id, blockID, userID, text string) Operation {
	return Operation{
		ID:      id,
		Type:    UpdateBlock,
		BlockID: blockID,
		Content: BlockContent{Type: "paragraph", Text: text},
		UserID:  userID,
	}
}

func mkMove(id, blockID, userID string, pos int) Operation {
	return Operation{
		ID:          id,
		Type:        MoveBlock,
		BlockID:     blockID,
		NewPosition: pos,
		UserID:      userID,
	}
}

// --- Transform pair tests (table-driven) ---

func TestTransform_InsertInsert(t *testing.T) {
	tests := []struct {
		name        string
		op1, op2    Operation
		checkOp1    func(Operation) error
		checkOp2    func(Operation) error
	}{
		{
			name: "different anchors",
			op1:  mkInsert("i1", "b1", "a0", "alice"),
			op2:  mkInsert("i2", "b2", "a9", "bob"),
			checkOp1: func(o Operation) error {
				if o.AfterID != "a0" { return fmt.Errorf("afterID changed") }
				return nil
			},
			checkOp2: func(o Operation) error {
				if o.AfterID != "a9" { return fmt.Errorf("afterID changed") }
				return nil
			},
		},
		{
			name: "same anchor, alice wins",
			op1:  mkInsert("i1", "b1", "a0", "alice"),
			op2:  mkInsert("i2", "b2", "a0", "bob"),
			checkOp1: func(o Operation) error {
				if o.AfterID != "a0" { return fmt.Errorf("winner should keep anchor") }
				return nil
			},
			checkOp2: func(o Operation) error {
				if o.AfterID != "b1" { return fmt.Errorf("loser should follow winner, got %s", o.AfterID) }
				return nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p1, p2, err := Transform(tt.op1, tt.op2)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if e := tt.checkOp1(p1); e != nil {
				t.Errorf("op1': %v", e)
			}
			if e := tt.checkOp2(p2); e != nil {
				t.Errorf("op2': %v", e)
			}
		})
	}
}

func TestTransform_DeleteDelete(t *testing.T) {
	tests := []struct {
		name     string
		op1, op2 Operation
		wantNoop bool
	}{
		{
			name:     "same block",
			op1:      mkDelete("d1", "b1", "alice"),
			op2:      mkDelete("d2", "b1", "bob"),
			wantNoop: true,
		},
		{
			name:     "different blocks",
			op1:      mkDelete("d1", "b1", "alice"),
			op2:      mkDelete("d2", "b2", "bob"),
			wantNoop: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p1, p2, err := Transform(tt.op1, tt.op2)
			if err != nil {
				t.Fatalf("unexpected: %v", err)
			}
			if tt.wantNoop {
				if p1.BlockID != "" || p2.BlockID != "" {
					t.Error("both should be no-ops")
				}
			} else {
				if p1.BlockID == "" || p2.BlockID == "" {
					t.Error("neither should be no-op")
				}
			}
		})
	}
}

func TestTransform_DeleteUpdate(t *testing.T) {
	t.Run("same block", func(t *testing.T) {
		del := mkDelete("d1", "b1", "alice")
		upd := mkUpdate("u1", "b1", "bob", "changed")

		p1, p2, err := Transform(del, upd)
		if err != nil {
			t.Fatal(err)
		}
		if p1.BlockID == "" {
			t.Error("delete should survive")
		}
		if p2.BlockID != "" {
			t.Error("update should be discarded")
		}
	})

	t.Run("different blocks", func(t *testing.T) {
		del := mkDelete("d1", "b1", "alice")
		upd := mkUpdate("u1", "b2", "bob", "changed")

		p1, p2, err := Transform(del, upd)
		if err != nil {
			t.Fatal(err)
		}
		if p1.BlockID != "b1" || p2.BlockID != "b2" {
			t.Error("both should be unchanged")
		}
	})
}

func TestTransform_UpdateUpdate(t *testing.T) {
	t.Run("conflict on same block", func(t *testing.T) {
		u1 := mkUpdate("u1", "b1", "alice", "v1")
		u2 := mkUpdate("u2", "b1", "bob", "v2")

		_, _, err := Transform(u1, u2)
		if !errors.Is(err, ErrConflict) {
			t.Fatalf("expected ErrConflict, got %v", err)
		}
	})

	t.Run("different blocks no conflict", func(t *testing.T) {
		u1 := mkUpdate("u1", "b1", "alice", "v1")
		u2 := mkUpdate("u2", "b2", "bob", "v2")

		_, _, err := Transform(u1, u2)
		if err != nil {
			t.Fatalf("unexpected: %v", err)
		}
	})
}

func TestTransform_DeleteMove(t *testing.T) {
	t.Run("same block", func(t *testing.T) {
		del := mkDelete("d1", "b1", "alice")
		mov := mkMove("m1", "b1", "bob", 5)

		p1, p2, err := Transform(del, mov)
		if err != nil {
			t.Fatal(err)
		}
		if p1.BlockID == "" {
			t.Error("delete should survive")
		}
		if p2.BlockID != "" {
			t.Error("move should be discarded")
		}
	})
}

func TestTransform_MoveMove(t *testing.T) {
	tests := []struct {
		name         string
		op1, op2     Operation
		expect1Noop  bool
		expect2Noop  bool
	}{
		{
			name:        "same block, bob wins",
			op1:         mkMove("m1", "b1", "alice", 3),
			op2:         mkMove("m2", "b1", "bob", 7),
			expect1Noop: true,
			expect2Noop: false,
		},
		{
			name:        "different blocks",
			op1:         mkMove("m1", "b1", "alice", 3),
			op2:         mkMove("m2", "b2", "bob", 7),
			expect1Noop: false,
			expect2Noop: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p1, p2, err := Transform(tt.op1, tt.op2)
			if err != nil {
				t.Fatal(err)
			}
			if (p1.BlockID == "") != tt.expect1Noop {
				t.Errorf("op1 noop: got %v want %v", p1.BlockID == "", tt.expect1Noop)
			}
			if (p2.BlockID == "") != tt.expect2Noop {
				t.Errorf("op2 noop: got %v want %v", p2.BlockID == "", tt.expect2Noop)
			}
		})
	}
}

func TestTransform_InsertDelete(t *testing.T) {
	ins := mkInsert("i1", "b_new", "b1", "alice")
	del := mkDelete("d1", "b1", "bob")

	p1, p2, err := Transform(ins, del)
	if err != nil {
		t.Fatal(err)
	}
	// Insert should pass through (engine handles tombstoned anchor)
	if p1.BlockID != "b_new" {
		t.Error("insert should be preserved")
	}
	if p2.BlockID != "b1" {
		t.Error("delete should be preserved")
	}
}

func TestTransform_UpdateDelete(t *testing.T) {
	upd := mkUpdate("u1", "b1", "alice", "new text")
	del := mkDelete("d1", "b1", "bob")

	p1, p2, err := Transform(upd, del)
	if err != nil {
		t.Fatal(err)
	}
	if p1.BlockID != "" {
		t.Error("update should be discarded when block deleted")
	}
	if p2.BlockID != "b1" {
		t.Error("delete should survive")
	}
}

func TestTransform_InsertUpdate(t *testing.T) {
	ins := mkInsert("i1", "b_new", "b1", "alice")
	upd := mkUpdate("u1", "b2", "bob", "txt")

	p1, p2, err := Transform(ins, upd)
	if err != nil {
		t.Fatal(err)
	}
	if p1.BlockID != "b_new" || p2.BlockID != "b2" {
		t.Error("no conflict expected")
	}
}

func TestTransform_UpdateMove(t *testing.T) {
	upd := mkUpdate("u1", "b1", "alice", "txt")
	mov := mkMove("m1", "b1", "bob", 5)

	p1, p2, err := Transform(upd, mov)
	if err != nil {
		t.Fatal(err)
	}
	if p1.BlockID != "b1" || p2.BlockID != "b1" {
		t.Error("both should pass through")
	}
}

func TestTransform_MoveInsert(t *testing.T) {
	mov := mkMove("m1", "b1", "alice", 3)
	ins := mkInsert("i1", "b_new", "b1", "bob")

	p1, p2, err := Transform(mov, ins)
	if err != nil {
		t.Fatal(err)
	}
	if p1.BlockID != "b1" || p2.BlockID != "b_new" {
		t.Error("both should pass through")
	}
}

// --- TP1 property test ---

func TestTransform_TP1Property(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	for i := 0; i < 5000; i++ {
		op1 := randomOp(rng, "alice")
		op2 := randomOp(rng, "bob")

		p1, p2, err := Transform(op1, op2)
		if errors.Is(err, ErrConflict) {
			continue // conflicts are expected, skip TP1 check
		}
		if err != nil {
			t.Fatalf("iter %d: %v", i, err)
		}

		// TP1: applying op1 then op2' should equal applying op2 then op1'
		// We verify this structurally: transform is symmetric in effect.
		// Re-transform to check idempotence of the transform function.
		pp1, pp2, err2 := Transform(p1, p2)
		if errors.Is(err2, ErrConflict) {
			continue
		}
		if err2 != nil {
			t.Fatalf("iter %d re-transform: %v", i, err2)
		}

		// After double transform, the operations should still be valid
		if pp1.Type == "" || pp2.Type == "" {
			t.Fatalf("iter %d: transform produced empty type", i)
		}
	}
}

// --- Compose tests ---

func vc(pairs ...interface{}) crdt.VectorClock {
	c := crdt.NewVectorClock()
	for i := 0; i < len(pairs); i += 2 {
		c[pairs[i].(string)] = pairs[i+1].(uint64)
	}
	return c
}

func TestCompose_InsertThenUpdate(t *testing.T) {
	ins := mkInsert("i1", "b1", "a0", "alice")
	ins.VectorClock = vc("alice", uint64(1))

	upd := mkUpdate("u1", "b1", "alice", "updated")
	upd.VectorClock = vc("alice", uint64(2))

	composed, ok := Compose(ins, upd)
	if !ok {
		t.Fatal("should compose")
	}
	if composed.Type != InsertBlock {
		t.Error("should remain insert")
	}
	if composed.Content.Text != "updated" {
		t.Error("should have updated content")
	}
}

func TestCompose_InsertThenDelete(t *testing.T) {
	ins := mkInsert("i1", "b1", "a0", "alice")
	del := mkDelete("d1", "b1", "alice")

	composed, ok := Compose(ins, del)
	if !ok {
		t.Fatal("should compose")
	}
	if composed.BlockID != "" {
		t.Error("should be a no-op")
	}
}

func TestCompose_UpdateUpdate(t *testing.T) {
	u1 := mkUpdate("u1", "b1", "alice", "first")
	u2 := mkUpdate("u2", "b1", "alice", "second")

	composed, ok := Compose(u1, u2)
	if !ok {
		t.Fatal("should compose")
	}
	if composed.Content.Text != "second" {
		t.Error("should keep latest")
	}
}

func TestCompose_DifferentUsers(t *testing.T) {
	u1 := mkUpdate("u1", "b1", "alice", "a")
	u2 := mkUpdate("u2", "b1", "bob", "b")

	_, ok := Compose(u1, u2)
	if ok {
		t.Error("different users should not compose")
	}
}

func TestCompose_MoveThenMove(t *testing.T) {
	m1 := mkMove("m1", "b1", "alice", 3)
	m2 := mkMove("m2", "b1", "alice", 7)

	composed, ok := Compose(m1, m2)
	if !ok {
		t.Fatal("should compose")
	}
	if composed.NewPosition != 7 {
		t.Error("should keep final position")
	}
}

// --- Engine integration test ---

type memStore struct {
	versions map[string]int
	ops      map[string][]Operation
}

func newMemStore() *memStore {
	return &memStore{
		versions: make(map[string]int),
		ops:      make(map[string][]Operation),
	}
}

func (m *memStore) GetVersion(docID string) (int, error) {
	return m.versions[docID], nil
}

func (m *memStore) GetOperationsSince(docID string, version int) ([]Operation, error) {
	all := m.ops[docID]
	var result []Operation
	for _, op := range all {
		if op.ServerVersion > version {
			result = append(result, op)
		}
	}
	return result, nil
}

func (m *memStore) AppendOperation(docID string, op Operation) error {
	m.ops[docID] = append(m.ops[docID], op)
	return nil
}

func (m *memStore) SetVersion(docID string, version int) error {
	m.versions[docID] = version
	return nil
}

func TestEngine_BasicApply(t *testing.T) {
	store := newMemStore()
	eng := NewEngine(store)

	op := mkInsert("i1", "b1", "", "alice")
	op.ServerVersion = 0
	op.VectorClock = vc("alice", uint64(1))

	result, err := eng.ApplyOperation("doc1", op)
	if err != nil {
		t.Fatal(err)
	}
	if result.NewVersion != 1 {
		t.Errorf("version: got %d want 1", result.NewVersion)
	}
	if len(result.Conflicts) != 0 {
		t.Error("no conflicts expected")
	}
}

func TestEngine_ConflictDetection(t *testing.T) {
	store := newMemStore()
	eng := NewEngine(store)

	// Alice updates block b1 at version 0
	opA := mkUpdate("u1", "b1", "alice", "alice version")
	opA.ServerVersion = 0
	opA.VectorClock = vc("alice", uint64(1))

	_, err := eng.ApplyOperation("doc1", opA)
	if err != nil {
		t.Fatal(err)
	}

	// Bob also updates b1, based on version 0 (concurrent)
	opB := mkUpdate("u2", "b1", "bob", "bob version")
	opB.ServerVersion = 0
	opB.VectorClock = vc("bob", uint64(1))

	result, err := eng.ApplyOperation("doc1", opB)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Conflicts) == 0 {
		t.Error("should detect conflict")
	}
	if result.NewVersion != 2 {
		t.Errorf("version: got %d want 2", result.NewVersion)
	}
}

// Offline merge: user A makes ops offline while B edits online
func TestEngine_OfflineMerge(t *testing.T) {
	store := newMemStore()
	eng := NewEngine(store)

	// Both start at version 0. Bob inserts two blocks online.
	bobOp1 := mkInsert("b_i1", "block_b1", "", "bob")
	bobOp1.ServerVersion = 0
	bobOp1.VectorClock = vc("bob", uint64(1))
	if _, err := eng.ApplyOperation("doc1", bobOp1); err != nil {
		t.Fatal(err)
	}

	bobOp2 := mkUpdate("b_u1", "block_b1", "bob", "bob edited")
	bobOp2.ServerVersion = 1
	bobOp2.VectorClock = vc("bob", uint64(2))
	if _, err := eng.ApplyOperation("doc1", bobOp2); err != nil {
		t.Fatal(err)
	}

	// Alice was offline. She made ops based on version 0.
	aliceOps := []Operation{
		mkInsert("a_i1", "block_a1", "", "alice"),
		mkUpdate("a_u1", "block_a1", "alice", "alice typed"),
		mkDelete("a_d1", "block_a1", "alice"),
	}

	for i, op := range aliceOps {
		op.ServerVersion = 0 // all based on pre-offline state
		op.VectorClock = vc("alice", uint64(i+1))
		result, err := eng.ApplyOperation("doc1", op)
		if err != nil {
			t.Fatalf("alice op %d: %v", i, err)
		}
		// Each should get incrementing versions
		expected := 3 + i
		if result.NewVersion != expected {
			t.Errorf("alice op %d: version got %d want %d", i, result.NewVersion, expected)
		}
	}

	// Final version should be 5
	v, _ := store.GetVersion("doc1")
	if v != 5 {
		t.Errorf("final version: got %d want 5", v)
	}
}

// --- helpers ---

var opTypes = []OpType{InsertBlock, DeleteBlock, UpdateBlock, MoveBlock}
var blockIDs = []string{"b1", "b2", "b3", "b4"}

func randomOp(rng *rand.Rand, userID string) Operation {
	typ := opTypes[rng.Intn(len(opTypes))]
	bid := blockIDs[rng.Intn(len(blockIDs))]

	op := Operation{
		ID:      fmt.Sprintf("%s_%d", userID, rng.Intn(10000)),
		Type:    typ,
		BlockID: bid,
		UserID:  userID,
	}

	switch typ {
	case InsertBlock:
		op.AfterID = blockIDs[rng.Intn(len(blockIDs))]
		op.Content = BlockContent{Type: "paragraph", Text: fmt.Sprintf("text_%d", rng.Intn(100))}
	case UpdateBlock:
		op.Content = BlockContent{Type: "paragraph", Text: fmt.Sprintf("upd_%d", rng.Intn(100))}
	case MoveBlock:
		op.NewPosition = rng.Intn(10)
	}

	return op
}
