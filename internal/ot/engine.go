package ot

import (
	"errors"
	"fmt"
	"sync"
)

// DocumentStore is the interface the engine uses to read/write document state.
// Implemented by the persistence layer (ScyllaDB store or in-memory for tests).
type DocumentStore interface {
	GetVersion(docID string) (int, error)
	GetOperationsSince(docID string, version int) ([]Operation, error)
	AppendOperation(docID string, op Operation) error
	SetVersion(docID string, version int) error
}

// Engine orchestrates OT for a single server instance.
type Engine struct {
	mu    sync.Mutex
	store DocumentStore
}

// NewEngine creates an engine backed by the given store.
func NewEngine(store DocumentStore) *Engine {
	return &Engine{store: store}
}

// ApplyOperation transforms an incoming operation against any operations
// that have been applied since the client's base version, then appends
// the result to the log.
func (e *Engine) ApplyOperation(docID string, op Operation) (*ApplyResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()

	currentVersion, err := e.store.GetVersion(docID)
	if err != nil {
		return nil, fmt.Errorf("ot: get version: %w", err)
	}

	history, err := e.store.GetOperationsSince(docID, op.ServerVersion)
	if err != nil {
		return nil, fmt.Errorf("ot: get history: %w", err)
	}

	transformed := copyOp(op)
	var conflicts []ConflictRecord

	for _, past := range history {
		var opPrime, pastPrime Operation
		var tErr error

		opPrime, pastPrime, tErr = Transform(transformed, past)
		if errors.Is(tErr, ErrConflict) {
			conflicts = append(conflicts, ConflictRecord{
				BlockID: transformed.BlockID,
				OpA:     transformed,
				OpB:     past,
			})
			// Keep going — let both ops through but mark the conflict
		} else if tErr != nil {
			return nil, fmt.Errorf("ot: transform: %w", tErr)
		}

		transformed = opPrime
		_ = pastPrime // server-side ops already applied
	}

	newVersion := currentVersion + 1
	transformed.ServerVersion = newVersion

	if err := e.store.AppendOperation(docID, transformed); err != nil {
		return nil, fmt.Errorf("ot: append: %w", err)
	}
	if err := e.store.SetVersion(docID, newVersion); err != nil {
		return nil, fmt.Errorf("ot: set version: %w", err)
	}

	return &ApplyResult{
		TransformedOp: transformed,
		NewVersion:    newVersion,
		Conflicts:     conflicts,
	}, nil
}
