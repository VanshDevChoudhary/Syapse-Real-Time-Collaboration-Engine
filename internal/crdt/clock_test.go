package crdt

import "testing"

func TestLamportClock_Increment(t *testing.T) {
	c := LamportClock{}
	c.Increment()
	if c.Value != 1 {
		t.Fatalf("expected 1, got %d", c.Value)
	}
	c.Increment()
	c.Increment()
	if c.Value != 3 {
		t.Fatalf("expected 3, got %d", c.Value)
	}
}

func TestLamportClock_Merge(t *testing.T) {
	tests := []struct {
		name     string
		local    uint64
		remote   uint64
		expected uint64
	}{
		{"remote ahead", 2, 5, 6},
		{"local ahead", 7, 3, 8},
		{"equal", 4, 4, 5},
		{"both zero", 0, 0, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := LamportClock{Value: tt.local}
			l.Merge(LamportClock{Value: tt.remote})
			if l.Value != tt.expected {
				t.Errorf("got %d, want %d", l.Value, tt.expected)
			}
		})
	}
}

func TestLamportClock_HappenedBefore(t *testing.T) {
	tests := []struct {
		name string
		a, b uint64
		want bool
	}{
		{"a < b", 1, 5, true},
		{"a > b", 5, 1, false},
		{"equal", 3, 3, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			a := LamportClock{Value: tt.a}
			b := LamportClock{Value: tt.b}
			if got := a.HappenedBefore(b); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVectorClock_Increment(t *testing.T) {
	vc := NewVectorClock()
	vc.Increment("alice")
	vc.Increment("alice")
	vc.Increment("bob")

	if vc["alice"] != 2 {
		t.Errorf("alice: got %d, want 2", vc["alice"])
	}
	if vc["bob"] != 1 {
		t.Errorf("bob: got %d, want 1", vc["bob"])
	}
}

func TestVectorClock_Merge(t *testing.T) {
	a := VectorClock{"alice": 3, "bob": 1}
	b := VectorClock{"alice": 1, "bob": 4, "carol": 2}
	a.Merge(b)

	want := VectorClock{"alice": 3, "bob": 4, "carol": 2}
	if !a.Equal(want) {
		t.Errorf("got %v, want %v", a, want)
	}
}

func TestVectorClock_HappenedBefore(t *testing.T) {
	tests := []struct {
		name string
		a, b VectorClock
		want bool
	}{
		{
			"sequential",
			VectorClock{"a": 1, "b": 1},
			VectorClock{"a": 2, "b": 2},
			true,
		},
		{
			"one element less",
			VectorClock{"a": 1, "b": 2},
			VectorClock{"a": 2, "b": 2},
			true,
		},
		{
			"equal clocks",
			VectorClock{"a": 2, "b": 2},
			VectorClock{"a": 2, "b": 2},
			false,
		},
		{
			"reversed",
			VectorClock{"a": 3, "b": 2},
			VectorClock{"a": 2, "b": 2},
			false,
		},
		{
			"concurrent split",
			VectorClock{"a": 3, "b": 1},
			VectorClock{"a": 1, "b": 3},
			false,
		},
		{
			"new node in other",
			VectorClock{"a": 1},
			VectorClock{"a": 1, "b": 1},
			true,
		},
		{
			"empty before non-empty",
			VectorClock{},
			VectorClock{"a": 1},
			true,
		},
		{
			"both empty",
			VectorClock{},
			VectorClock{},
			false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.HappenedBefore(tt.b); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVectorClock_Concurrent(t *testing.T) {
	tests := []struct {
		name string
		a, b VectorClock
		want bool
	}{
		{
			"concurrent",
			VectorClock{"a": 3, "b": 1},
			VectorClock{"a": 1, "b": 3},
			true,
		},
		{
			"sequential not concurrent",
			VectorClock{"a": 1},
			VectorClock{"a": 2},
			false,
		},
		{
			"equal not concurrent",
			VectorClock{"a": 1, "b": 1},
			VectorClock{"a": 1, "b": 1},
			false,
		},
		{
			"disjoint keys",
			VectorClock{"a": 2},
			VectorClock{"b": 2},
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.a.Concurrent(tt.b); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestVectorClock_Sum(t *testing.T) {
	vc := VectorClock{"a": 3, "b": 5, "c": 2}
	if got := vc.Sum(); got != 10 {
		t.Errorf("got %d, want 10", got)
	}
}

func TestVectorClock_Copy(t *testing.T) {
	original := VectorClock{"a": 1, "b": 2}
	cp := original.Copy()

	cp["a"] = 99
	if original["a"] != 1 {
		t.Fatal("copy mutated original")
	}
}
