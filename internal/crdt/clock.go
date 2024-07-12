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
