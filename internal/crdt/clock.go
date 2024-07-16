package crdt

import "sync"

// LamportClock tracks logical time for a single process.
type LamportClock struct {
	mu    sync.Mutex
	Value uint64
}

// Increment advances the clock for a local event.
func (l *LamportClock) Increment() {
	l.mu.Lock()
	l.Value++
	l.mu.Unlock()
}

// Merge updates the clock on receiving a remote timestamp.
// Sets value to max(local, remote) + 1.
func (l *LamportClock) Merge(other LamportClock) {
	l.mu.Lock()
	if other.Value > l.Value {
		l.Value = other.Value
	}
	l.Value++
	l.mu.Unlock()
}

// HappenedBefore returns true if this clock's value is strictly less
// than the other clock's value.
func (l *LamportClock) HappenedBefore(other LamportClock) bool {
	return l.Value < other.Value
}

// VectorClock tracks logical time across multiple nodes.
// Keys are node/user IDs, values are monotonic counters.
type VectorClock map[string]uint64

// NewVectorClock creates an empty vector clock.
func NewVectorClock() VectorClock {
	return make(VectorClock)
}

// Increment bumps the counter for the given node.
func (vc VectorClock) Increment(nodeID string) {
	vc[nodeID]++
}

// Merge performs element-wise max with another vector clock.
func (vc VectorClock) Merge(other VectorClock) {
	for k, v := range other {
		if v > vc[k] {
			vc[k] = v
		}
	}
}

// HappenedBefore returns true when every element in vc is ≤ the
// corresponding element in other, and at least one is strictly less.
func (vc VectorClock) HappenedBefore(other VectorClock) bool {
	atLeastOneLess := false

	for k, v := range vc {
		ov := other[k]
		if v > ov {
			return false
		}
		if v < ov {
			atLeastOneLess = true
		}
	}

	// Check keys in other that aren't in vc (implicitly 0 in vc)
	for k, v := range other {
		if _, exists := vc[k]; !exists && v > 0 {
			atLeastOneLess = true
		}
	}

	return atLeastOneLess
}

// Concurrent returns true when neither clock happened before the other
// and they are not equal. Equal clocks represent the same causal history.
func (vc VectorClock) Concurrent(other VectorClock) bool {
	return !vc.Equal(other) && !vc.HappenedBefore(other) && !other.HappenedBefore(vc)
}

// Sum returns the total of all counters. Used as a Lamport-equivalent
// tiebreaker when comparing concurrent vector clocks.
func (vc VectorClock) Sum() uint64 {
	var total uint64
	for _, v := range vc {
		total += v
	}
	return total
}

// Copy returns a deep copy of the vector clock.
// Zero-valued entries are omitted since they're semantically absent.
func (vc VectorClock) Copy() VectorClock {
	cp := make(VectorClock, len(vc))
	for k, v := range vc {
		if v > 0 {
			cp[k] = v
		}
	}
	return cp
}

// Equal checks if two vector clocks represent the same logical time.
// Missing keys are treated as zero.
func (vc VectorClock) Equal(other VectorClock) bool {
	for k, v := range vc {
		if v != other[k] {
			return false
		}
	}
	for k, v := range other {
		if _, exists := vc[k]; !exists && v != 0 {
			return false
		}
	}
	return true
}
