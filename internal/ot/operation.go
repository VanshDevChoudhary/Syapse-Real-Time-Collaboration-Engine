package ot

import (
	"fmt"

	"github.com/VanshDevChoudhary/synapse/internal/crdt"
)

type OpType string

const (
	InsertBlock OpType = "insert_block"
	DeleteBlock OpType = "delete_block"
	UpdateBlock OpType = "update_block"
	MoveBlock   OpType = "move_block"
)

// BlockContent holds the payload for insert and update operations.
type BlockContent struct {
	Type string                 `json:"type"` // paragraph, heading, list, code
	Text string                 `json:"text"`
	Meta map[string]interface{} `json:"meta,omitempty"`
}

// Operation represents a single document mutation.
type Operation struct {
	ID            string           `json:"id"`
	Type          OpType           `json:"type"`
	BlockID       string           `json:"block_id,omitempty"`
	AfterID       string           `json:"after_id,omitempty"`
	Content       BlockContent     `json:"content,omitempty"`
	NewPosition   int              `json:"new_position,omitempty"`
	UserID        string           `json:"user_id"`
	VectorClock   crdt.VectorClock `json:"vector_clock"`
	ServerVersion int              `json:"server_version"`
}

// ApplyResult is returned by the engine after processing an operation.
type ApplyResult struct {
	TransformedOp Operation
	NewVersion    int
	Conflicts     []ConflictRecord
}

// ConflictRecord captures a detected conflict between two operations.
type ConflictRecord struct {
	BlockID string
	OpA     Operation
	OpB     Operation
}

// OpError is a domain error for the OT package.
type OpError struct {
	Code    string
	Message string
}

func (e *OpError) Error() string {
	return fmt.Sprintf("ot: %s: %s", e.Code, e.Message)
}

var (
	ErrConflict       = &OpError{Code: "conflict", Message: "concurrent updates to same block"}
	ErrDeletedBlock   = &OpError{Code: "deleted_block", Message: "operation targets a deleted block"}
	ErrInvalidOp      = &OpError{Code: "invalid_op", Message: "malformed operation"}
	ErrUnknownOpType  = &OpError{Code: "unknown_type", Message: "unrecognized operation type"}
	ErrVersionMissing = &OpError{Code: "version_gap", Message: "missing operations in history"}
)
