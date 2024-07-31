package crdt

import (
	"math/rand"
	"reflect"
	"testing"
	"time"
)

func mkPresence(userID string, clock VectorClock, cursor CursorPos, sel *SelectionRange, status map[string]bool, typing bool, ts time.Time) PresenceState {
	return PresenceState{
		UserID:    userID,
		Cursor:    cursor,
		Selection: sel,
		Status:    status,
		Typing:    typing,
		Clock:     clock,
		UpdatedAt: ts,
	}
}

func presenceEqual(a, b PresenceState) bool {
	if a.UserID != b.UserID {
		return false
	}
	if a.Cursor != b.Cursor {
		return false
	}
	if (a.Selection == nil) != (b.Selection == nil) {
		return false
	}
	if a.Selection != nil && *a.Selection != *b.Selection {
		return false
	}
	if a.Typing != b.Typing {
		return false
	}
	if !a.Clock.Equal(b.Clock) {
		return false
	}
	if !a.UpdatedAt.Equal(b.UpdatedAt) {
		return false
	}
	if len(a.Status) != len(b.Status) {
		return false
	}
	for k, v := range a.Status {
		if b.Status[k] != v {
			return false
		}
	}
	return true
}

var baseTime = time.Date(2024, 6, 1, 12, 0, 0, 0, time.UTC)

func TestMergePresence(t *testing.T) {
	tests := []struct {
		name string
		a, b PresenceState
		want PresenceState
	}{
		{
			name: "b strictly newer",
			a: mkPresence("u1",
				VectorClock{"u1": 1},
				CursorPos{"blk-1", 5}, nil,
				map[string]bool{"online": true}, false,
				baseTime,
			),
			b: mkPresence("u1",
				VectorClock{"u1": 3},
				CursorPos{"blk-2", 10}, nil,
				map[string]bool{"online": true, "focused": true}, true,
				baseTime.Add(time.Second),
			),
			want: mkPresence("u1",
				VectorClock{"u1": 3},
				CursorPos{"blk-2", 10}, nil, // blk-2 > blk-1
				map[string]bool{"online": true, "focused": true}, true,
				baseTime.Add(time.Second),
			),
		},
		{
			name: "a strictly newer",
			a: mkPresence("u1",
				VectorClock{"u1": 5, "u2": 2},
				CursorPos{"blk-3", 0}, nil,
				map[string]bool{"away": true}, false,
				baseTime.Add(2*time.Second),
			),
			b: mkPresence("u1",
				VectorClock{"u1": 3, "u2": 1},
				CursorPos{"blk-1", 7}, nil,
				map[string]bool{"online": true}, true,
				baseTime,
			),
			want: mkPresence("u1",
				VectorClock{"u1": 5, "u2": 2},
				CursorPos{"blk-3", 0}, nil, // blk-3 > blk-1
				map[string]bool{"away": true, "online": true}, true, // union, OR
				baseTime.Add(2*time.Second),
			),
		},
		{
			name: "concurrent — greater cursor wins",
			a: mkPresence("u1",
				VectorClock{"u1": 3, "u2": 1},
				CursorPos{"blk-a", 2},
				&SelectionRange{CursorPos{"blk-a", 2}, CursorPos{"blk-a", 8}},
				map[string]bool{"online": true},
				false,
				baseTime,
			),
			b: mkPresence("u1",
				VectorClock{"u1": 1, "u2": 5},
				CursorPos{"blk-b", 15},
				&SelectionRange{CursorPos{"blk-b", 10}, CursorPos{"blk-b", 20}},
				map[string]bool{"focused": true},
				true,
				baseTime.Add(time.Second),
			),
			want: mkPresence("u1",
				VectorClock{"u1": 3, "u2": 5},
				CursorPos{"blk-b", 15}, // blk-b > blk-a
				&SelectionRange{CursorPos{"blk-b", 10}, CursorPos{"blk-b", 20}},
				map[string]bool{"online": true, "focused": true},
				true,
				baseTime.Add(time.Second),
			),
		},
		{
			name: "concurrent — lexicographic tiebreak",
			a: mkPresence("u1",
				VectorClock{"u1": 2, "u2": 3},
				CursorPos{"blk-a", 0}, nil,
				map[string]bool{"a-flag": true}, true,
				baseTime,
			),
			b: mkPresence("u1",
				VectorClock{"u1": 3, "u2": 2},
				CursorPos{"blk-b", 99}, nil,
				map[string]bool{"b-flag": true}, false,
				baseTime.Add(3*time.Second),
			),
			want: mkPresence("u1",
				VectorClock{"u1": 3, "u2": 3},
				CursorPos{"blk-b", 99}, nil, // blk-b > blk-a
				map[string]bool{"a-flag": true, "b-flag": true},
				true,
				baseTime.Add(3*time.Second),
			),
		},
		{
			name: "status false values excluded",
			a: mkPresence("u1",
				VectorClock{"u1": 2, "u2": 1},
				CursorPos{"b", 0}, nil,
				map[string]bool{"online": true, "stale": false},
				false, baseTime,
			),
			b: mkPresence("u1",
				VectorClock{"u1": 1, "u2": 2},
				CursorPos{"b", 0}, nil,
				map[string]bool{"focused": true},
				false, baseTime,
			),
			want: mkPresence("u1",
				VectorClock{"u1": 2, "u2": 2},
				CursorPos{"b", 0}, nil,
				map[string]bool{"online": true, "focused": true},
				false, baseTime,
			),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MergePresence(tt.a, tt.b)
			if !presenceEqual(got, tt.want) {
				t.Errorf("\ngot:  %+v\nwant: %+v", got, tt.want)
			}
		})
	}
}

func TestMergePresence_Commutativity(t *testing.T) {
	a := mkPresence("u1",
		VectorClock{"u1": 3, "u2": 1},
		CursorPos{"blk-1", 5},
		&SelectionRange{CursorPos{"blk-1", 5}, CursorPos{"blk-1", 10}},
		map[string]bool{"online": true}, true,
		baseTime,
	)
	b := mkPresence("u1",
		VectorClock{"u1": 1, "u2": 4},
		CursorPos{"blk-2", 12}, nil,
		map[string]bool{"away": true}, false,
		baseTime.Add(time.Second),
	)

	ab := MergePresence(a, b)
	ba := MergePresence(b, a)
	if !presenceEqual(ab, ba) {
		t.Errorf("not commutative:\nMerge(a,b) = %+v\nMerge(b,a) = %+v", ab, ba)
	}
}

func TestMergePresence_Associativity(t *testing.T) {
	a := mkPresence("u1",
		VectorClock{"u1": 3, "u2": 1},
		CursorPos{"b1", 0}, nil,
		map[string]bool{"x": true}, false, baseTime,
	)
	b := mkPresence("u1",
		VectorClock{"u1": 1, "u2": 3},
		CursorPos{"b2", 5}, nil,
		map[string]bool{"y": true}, true, baseTime.Add(time.Second),
	)
	c := mkPresence("u1",
		VectorClock{"u1": 2, "u3": 2},
		CursorPos{"b3", 10}, nil,
		map[string]bool{"z": true}, false, baseTime.Add(2*time.Second),
	)

	ab_c := MergePresence(MergePresence(a, b), c)
	a_bc := MergePresence(a, MergePresence(b, c))
	if !presenceEqual(ab_c, a_bc) {
		t.Errorf("not associative:\n(a*b)*c = %+v\na*(b*c) = %+v", ab_c, a_bc)
	}
}

func TestMergePresence_Idempotency(t *testing.T) {
	a := mkPresence("u1",
		VectorClock{"u1": 2, "u2": 3},
		CursorPos{"blk-1", 7},
		&SelectionRange{CursorPos{"blk-1", 5}, CursorPos{"blk-1", 10}},
		map[string]bool{"online": true, "focused": true},
		true, baseTime,
	)

	merged := MergePresence(a, a)
	if !presenceEqual(merged, a) {
		t.Errorf("not idempotent:\noriginal = %+v\nmerged   = %+v", a, merged)
	}
}

// randomPresence generates a random PresenceState for fuzz testing.
func randomPresence(rng *rand.Rand) PresenceState {
	nodes := []string{"n1", "n2", "n3"}
	vc := NewVectorClock()
	for _, n := range nodes {
		if rng.Intn(3) > 0 {
			vc[n] = uint64(rng.Intn(10))
		}
	}

	blocks := []string{"b1", "b2", "b3"}
	cursor := CursorPos{
		BlockID: blocks[rng.Intn(len(blocks))],
		Offset:  rng.Intn(100),
	}

	var sel *SelectionRange
	if rng.Intn(2) == 0 {
		sel = &SelectionRange{
			Start: CursorPos{blocks[rng.Intn(len(blocks))], rng.Intn(50)},
			End:   CursorPos{blocks[rng.Intn(len(blocks))], 50 + rng.Intn(50)},
		}
	}

	flags := []string{"online", "away", "focused", "idle"}
	status := make(map[string]bool)
	for _, f := range flags {
		if rng.Intn(3) == 0 {
			status[f] = true
		}
	}

	return PresenceState{
		UserID:    "u1",
		Cursor:    cursor,
		Selection: sel,
		Status:    status,
		Typing:    rng.Intn(2) == 0,
		Clock:     vc,
		UpdatedAt: baseTime.Add(time.Duration(rng.Intn(1000)) * time.Millisecond),
	}
}

func TestMergePresence_FuzzProperties(t *testing.T) {
	rng := rand.New(rand.NewSource(42))

	for i := 0; i < 10000; i++ {
		a := randomPresence(rng)
		b := randomPresence(rng)
		c := randomPresence(rng)

		ab := MergePresence(a, b)
		ba := MergePresence(b, a)
		if !presenceEqual(ab, ba) {
			t.Fatalf("iteration %d: commutativity violated\na=%+v\nb=%+v\nMerge(a,b)=%+v\nMerge(b,a)=%+v",
				i, a, b, ab, ba)
		}

		ab_c := MergePresence(ab, c)
		a_bc := MergePresence(a, MergePresence(b, c))
		if !presenceEqual(ab_c, a_bc) {
			t.Fatalf("iteration %d: associativity violated\na=%+v\nb=%+v\nc=%+v",
				i, a, b, c)
		}
	}
}

func TestMergePresence_FuzzIdempotency(t *testing.T) {
	rng := rand.New(rand.NewSource(99))

	for i := 0; i < 10000; i++ {
		a := randomPresence(rng)
		if !presenceEqual(MergePresence(a, a), a) {
			t.Fatalf("iteration %d: idempotency violated for %+v", i, a)
		}
	}
}

func TestMergePresence_NilSelection(t *testing.T) {
	a := mkPresence("u1",
		VectorClock{"u1": 2},
		CursorPos{"b", 0}, nil,
		map[string]bool{}, false, baseTime,
	)
	b := mkPresence("u1",
		VectorClock{"u1": 3},
		CursorPos{"b", 5},
		&SelectionRange{CursorPos{"b", 3}, CursorPos{"b", 8}},
		map[string]bool{}, false, baseTime,
	)

	got := MergePresence(a, b)
	if got.Selection == nil {
		t.Error("expected selection from b (strictly newer)")
	}
	if !reflect.DeepEqual(got.Selection, b.Selection) {
		t.Errorf("got %+v, want %+v", got.Selection, b.Selection)
	}
}
