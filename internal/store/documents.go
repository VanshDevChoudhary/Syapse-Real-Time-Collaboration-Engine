package store

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"time"

	"github.com/gocql/gocql"
	"github.com/VanshDevChoudhary/synapse/internal/crdt"
	"github.com/VanshDevChoudhary/synapse/internal/ot"
	"github.com/VanshDevChoudhary/synapse/pkg/types"
)

var (
	ErrDocumentNotFound = errors.New("document not found")
	ErrBlockNotFound    = errors.New("block not found")
	ErrConflictNotFound = errors.New("conflict not found")
)

// DocumentStore handles document, block, and operation persistence.
// Also implements ot.DocumentStore for the OT engine.
type DocumentStore struct {
	session *gocql.Session
}

// NewDocumentStore returns a store backed by the given session.
func NewDocumentStore(session *gocql.Session) *DocumentStore {
	return &DocumentStore{session: session}
}

// CreateDocument inserts a new document linked to a channel.
func (s *DocumentStore) CreateDocument(ctx context.Context, title, channelID, createdBy string) (*types.Document, error) {
	id, _ := gocql.RandomUUID()
	chUUID, err := gocql.ParseUUID(channelID)
	if err != nil {
		return nil, err
	}
	creatorUUID, err := gocql.ParseUUID(createdBy)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	doc := &types.Document{
		ID:        id.String(),
		Title:     title,
		ChannelID: channelID,
		CreatedBy: createdBy,
		Version:   0,
		CreatedAt: now,
		UpdatedAt: now,
	}

	if err := s.session.Query(
		"INSERT INTO documents (id, title, channel_id, created_by, version, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)",
		id, title, chUUID, creatorUUID, 0, now, now,
	).WithContext(ctx).Exec(); err != nil {
		return nil, err
	}

	if err := s.session.Query(
		"INSERT INTO documents_by_channel (channel_id, document_id, title, created_at) VALUES (?, ?, ?, ?)",
		chUUID, id, title, now,
	).WithContext(ctx).Exec(); err != nil {
		return nil, err
	}

	return doc, nil
}

// GetDocument fetches a document by ID.
func (s *DocumentStore) GetDocument(ctx context.Context, id string) (*types.Document, error) {
	uid, err := gocql.ParseUUID(id)
	if err != nil {
		return nil, ErrDocumentNotFound
	}

	var (
		doc     types.Document
		docID   gocql.UUID
		chID    gocql.UUID
		creator gocql.UUID
	)

	err = s.session.Query(
		"SELECT id, title, channel_id, created_by, version, created_at, updated_at FROM documents WHERE id = ?", uid,
	).WithContext(ctx).Scan(&docID, &doc.Title, &chID, &creator, &doc.Version, &doc.CreatedAt, &doc.UpdatedAt)
	if err != nil {
		if err == gocql.ErrNotFound {
			return nil, ErrDocumentNotFound
		}
		return nil, err
	}

	doc.ID = docID.String()
	doc.ChannelID = chID.String()
	doc.CreatedBy = creator.String()
	return &doc, nil
}

// GetDocumentsByChannel returns all documents in a channel, newest first.
func (s *DocumentStore) GetDocumentsByChannel(ctx context.Context, channelID string) ([]types.Document, error) {
	chUUID, err := gocql.ParseUUID(channelID)
	if err != nil {
		return nil, err
	}

	iter := s.session.Query(
		"SELECT document_id, title, created_at FROM documents_by_channel WHERE channel_id = ?", chUUID,
	).WithContext(ctx).Iter()

	var docs []types.Document
	var docID gocql.UUID

	for {
		var d types.Document
		if !iter.Scan(&docID, &d.Title, &d.CreatedAt) {
			break
		}
		d.ID = docID.String()
		d.ChannelID = channelID
		docs = append(docs, d)
	}

	if err := iter.Close(); err != nil {
		return nil, err
	}
	return docs, nil
}

// GetBlocks returns all blocks for a document sorted by position.
func (s *DocumentStore) GetBlocks(ctx context.Context, docID string) ([]types.DocumentBlock, error) {
	dUUID, err := gocql.ParseUUID(docID)
	if err != nil {
		return nil, err
	}

	iter := s.session.Query(
		"SELECT document_id, block_id, type, content, position, version, updated_by, updated_at FROM document_blocks WHERE document_id = ?", dUUID,
	).WithContext(ctx).Iter()

	var blocks []types.DocumentBlock
	var dID, bID, uBy gocql.UUID

	for {
		var b types.DocumentBlock
		if !iter.Scan(&dID, &bID, &b.Type, &b.Content, &b.Position, &b.Version, &uBy, &b.UpdatedAt) {
			break
		}
		b.DocumentID = dID.String()
		b.BlockID = bID.String()
		if uBy.String() != "00000000-0000-0000-0000-000000000000" {
			b.UpdatedBy = uBy.String()
		}
		blocks = append(blocks, b)
	}

	if err := iter.Close(); err != nil {
		return nil, err
	}

	sort.Slice(blocks, func(i, j int) bool {
		return blocks[i].Position < blocks[j].Position
	})
	return blocks, nil
}

// InsertBlock adds a new block to a document.
func (s *DocumentStore) InsertBlock(ctx context.Context, docID, blockID, blockType, content string, position int, userID string) error {
	dUUID, err := gocql.ParseUUID(docID)
	if err != nil {
		return err
	}
	bUUID, err := gocql.ParseUUID(blockID)
	if err != nil {
		return err
	}
	uUUID, err := gocql.ParseUUID(userID)
	if err != nil {
		return err
	}

	return s.session.Query(
		"INSERT INTO document_blocks (document_id, block_id, type, content, position, version, updated_by, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		dUUID, bUUID, blockType, content, position, 1, uUUID, time.Now(),
	).WithContext(ctx).Exec()
}

// UpdateBlock modifies a block's type and content.
func (s *DocumentStore) UpdateBlock(ctx context.Context, docID, blockID, blockType, content, userID string) error {
	dUUID, err := gocql.ParseUUID(docID)
	if err != nil {
		return err
	}
	bUUID, err := gocql.ParseUUID(blockID)
	if err != nil {
		return err
	}
	uUUID, err := gocql.ParseUUID(userID)
	if err != nil {
		return err
	}

	var currentVersion int
	if err := s.session.Query(
		"SELECT version FROM document_blocks WHERE document_id = ? AND block_id = ?", dUUID, bUUID,
	).WithContext(ctx).Scan(&currentVersion); err != nil && err != gocql.ErrNotFound {
		return err
	}

	return s.session.Query(
		"UPDATE document_blocks SET type = ?, content = ?, version = ?, updated_by = ?, updated_at = ? WHERE document_id = ? AND block_id = ?",
		blockType, content, currentVersion+1, uUUID, time.Now(), dUUID, bUUID,
	).WithContext(ctx).Exec()
}

// DeleteBlock removes a block from a document.
func (s *DocumentStore) DeleteBlock(ctx context.Context, docID, blockID string) error {
	dUUID, err := gocql.ParseUUID(docID)
	if err != nil {
		return err
	}
	bUUID, err := gocql.ParseUUID(blockID)
	if err != nil {
		return err
	}

	return s.session.Query(
		"DELETE FROM document_blocks WHERE document_id = ? AND block_id = ?", dUUID, bUUID,
	).WithContext(ctx).Exec()
}

// MoveBlock updates a block's position.
func (s *DocumentStore) MoveBlock(ctx context.Context, docID, blockID string, newPosition int, userID string) error {
	dUUID, err := gocql.ParseUUID(docID)
	if err != nil {
		return err
	}
	bUUID, err := gocql.ParseUUID(blockID)
	if err != nil {
		return err
	}
	uUUID, err := gocql.ParseUUID(userID)
	if err != nil {
		return err
	}

	return s.session.Query(
		"UPDATE document_blocks SET position = ?, updated_by = ?, updated_at = ? WHERE document_id = ? AND block_id = ?",
		newPosition, uUUID, time.Now(), dUUID, bUUID,
	).WithContext(ctx).Exec()
}

// ApplyBlockOp applies a transformed OT operation to the block table.
func (s *DocumentStore) ApplyBlockOp(ctx context.Context, docID string, op ot.Operation) error {
	if op.BlockID == "" {
		return nil
	}

	switch op.Type {
	case ot.InsertBlock:
		blocks, err := s.GetBlocks(ctx, docID)
		if err != nil {
			return err
		}

		pos := 0
		if op.AfterID != "" {
			for _, b := range blocks {
				if b.BlockID == op.AfterID {
					pos = b.Position + 1
					break
				}
			}
		}

		// shift blocks at or after the insertion point
		for _, b := range blocks {
			if b.Position >= pos {
				s.updateBlockPosition(ctx, docID, b.BlockID, b.Position+1)
			}
		}

		return s.InsertBlock(ctx, docID, op.BlockID, op.Content.Type, op.Content.Text, pos, op.UserID)

	case ot.UpdateBlock:
		return s.UpdateBlock(ctx, docID, op.BlockID, op.Content.Type, op.Content.Text, op.UserID)

	case ot.DeleteBlock:
		return s.DeleteBlock(ctx, docID, op.BlockID)

	case ot.MoveBlock:
		return s.MoveBlock(ctx, docID, op.BlockID, op.NewPosition, op.UserID)
	}

	return nil
}

func (s *DocumentStore) updateBlockPosition(ctx context.Context, docID, blockID string, position int) {
	dUUID, _ := gocql.ParseUUID(docID)
	bUUID, _ := gocql.ParseUUID(blockID)
	s.session.Query(
		"UPDATE document_blocks SET position = ? WHERE document_id = ? AND block_id = ?",
		position, dUUID, bUUID,
	).WithContext(ctx).Exec()
}

// --- OT DocumentStore interface implementation ---

// GetVersion returns the current version of a document.
func (s *DocumentStore) GetVersion(docID string) (int, error) {
	uid, err := gocql.ParseUUID(docID)
	if err != nil {
		return 0, ErrDocumentNotFound
	}

	var version int
	err = s.session.Query(
		"SELECT version FROM documents WHERE id = ?", uid,
	).Scan(&version)
	if err != nil {
		if err == gocql.ErrNotFound {
			return 0, ErrDocumentNotFound
		}
		return 0, err
	}
	return version, nil
}

// GetOperationsSince returns all operations after the given server version.
func (s *DocumentStore) GetOperationsSince(docID string, version int) ([]ot.Operation, error) {
	dUUID, err := gocql.ParseUUID(docID)
	if err != nil {
		return nil, err
	}

	iter := s.session.Query(
		"SELECT operation_id, user_id, op_type, op_data, vector_clock, server_version, created_at FROM document_operations WHERE document_id = ?", dUUID,
	).Iter()

	var ops []ot.Operation
	var opID gocql.UUID
	var userID gocql.UUID
	var opType, opData, vcJSON string
	var serverVersion int
	var createdAt time.Time

	for iter.Scan(&opID, &userID, &opType, &opData, &vcJSON, &serverVersion, &createdAt) {
		if serverVersion <= version {
			continue
		}

		op, err := deserializeOp(opID.String(), userID.String(), opType, opData, vcJSON, serverVersion)
		if err != nil {
			continue
		}
		ops = append(ops, op)
	}

	if err := iter.Close(); err != nil {
		return nil, err
	}
	return ops, nil
}

// AppendOperation inserts a new operation into the operation log.
func (s *DocumentStore) AppendOperation(docID string, op ot.Operation) error {
	dUUID, err := gocql.ParseUUID(docID)
	if err != nil {
		return err
	}
	uUUID, err := gocql.ParseUUID(op.UserID)
	if err != nil {
		return err
	}

	opID := gocql.TimeUUID()
	opData, err := serializeOpData(op)
	if err != nil {
		return err
	}

	vcJSON, err := json.Marshal(op.VectorClock)
	if err != nil {
		return err
	}

	return s.session.Query(
		"INSERT INTO document_operations (document_id, operation_id, user_id, op_type, op_data, vector_clock, server_version, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		dUUID, opID, uUUID, string(op.Type), opData, string(vcJSON), op.ServerVersion, time.Now(),
	).Exec()
}

// SetVersion updates the document's current version.
func (s *DocumentStore) SetVersion(docID string, version int) error {
	uid, err := gocql.ParseUUID(docID)
	if err != nil {
		return err
	}

	return s.session.Query(
		"UPDATE documents SET version = ?, updated_at = ? WHERE id = ?",
		version, time.Now(), uid,
	).Exec()
}

// --- Conflict Markers ---

// CreateConflictMarker inserts a conflict record for a document.
func (s *DocumentStore) CreateConflictMarker(ctx context.Context, docID, blockID string, versionA, versionB, userA, userB string) (*types.ConflictMarker, error) {
	dUUID, err := gocql.ParseUUID(docID)
	if err != nil {
		return nil, err
	}
	bUUID, err := gocql.ParseUUID(blockID)
	if err != nil {
		return nil, err
	}
	uaUUID, err := gocql.ParseUUID(userA)
	if err != nil {
		return nil, err
	}
	ubUUID, err := gocql.ParseUUID(userB)
	if err != nil {
		return nil, err
	}

	cID, _ := gocql.RandomUUID()
	now := time.Now()

	cm := &types.ConflictMarker{
		DocumentID: docID,
		ConflictID: cID.String(),
		BlockID:    blockID,
		VersionA:   versionA,
		VersionB:   versionB,
		UserA:      userA,
		UserB:      userB,
		Resolved:   false,
		CreatedAt:  now,
	}

	if err := s.session.Query(
		"INSERT INTO conflict_markers (document_id, conflict_id, block_id, version_a, version_b, user_a, user_b, resolved, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)",
		dUUID, cID, bUUID, versionA, versionB, uaUUID, ubUUID, false, now,
	).WithContext(ctx).Exec(); err != nil {
		return nil, err
	}

	return cm, nil
}

// ResolveConflictMarker marks a conflict as resolved.
func (s *DocumentStore) ResolveConflictMarker(ctx context.Context, docID, conflictID, resolvedBy, resolution string) error {
	dUUID, err := gocql.ParseUUID(docID)
	if err != nil {
		return err
	}
	cUUID, err := gocql.ParseUUID(conflictID)
	if err != nil {
		return err
	}
	rbUUID, err := gocql.ParseUUID(resolvedBy)
	if err != nil {
		return err
	}

	return s.session.Query(
		"UPDATE conflict_markers SET resolved = ?, resolved_by = ?, resolution = ? WHERE document_id = ? AND conflict_id = ?",
		true, rbUUID, resolution, dUUID, cUUID,
	).WithContext(ctx).Exec()
}

// GetConflicts returns unresolved conflicts for a document.
func (s *DocumentStore) GetConflicts(ctx context.Context, docID string) ([]types.ConflictMarker, error) {
	dUUID, err := gocql.ParseUUID(docID)
	if err != nil {
		return nil, err
	}

	iter := s.session.Query(
		"SELECT document_id, conflict_id, block_id, version_a, version_b, user_a, user_b, resolved, resolved_by, resolution, created_at FROM conflict_markers WHERE document_id = ?", dUUID,
	).WithContext(ctx).Iter()

	var conflicts []types.ConflictMarker
	var dID, cID, bID, uA, uB, rBy gocql.UUID

	for {
		var c types.ConflictMarker
		if !iter.Scan(&dID, &cID, &bID, &c.VersionA, &c.VersionB, &uA, &uB, &c.Resolved, &rBy, &c.Resolution, &c.CreatedAt) {
			break
		}
		if c.Resolved {
			continue
		}
		c.DocumentID = dID.String()
		c.ConflictID = cID.String()
		c.BlockID = bID.String()
		c.UserA = uA.String()
		c.UserB = uB.String()
		if rBy.String() != "00000000-0000-0000-0000-000000000000" {
			c.ResolvedBy = rBy.String()
		}
		conflicts = append(conflicts, c)
	}

	if err := iter.Close(); err != nil {
		return nil, err
	}
	return conflicts, nil
}

// GetOperationLog returns all operations for a document in order.
func (s *DocumentStore) GetOperationLog(ctx context.Context, docID string) ([]types.DocumentOperation, error) {
	dUUID, err := gocql.ParseUUID(docID)
	if err != nil {
		return nil, err
	}

	iter := s.session.Query(
		"SELECT document_id, operation_id, user_id, op_type, op_data, vector_clock, server_version, created_at FROM document_operations WHERE document_id = ?", dUUID,
	).WithContext(ctx).Iter()

	var ops []types.DocumentOperation
	var dID, opID, uID gocql.UUID

	for {
		var o types.DocumentOperation
		if !iter.Scan(&dID, &opID, &uID, &o.OpType, &o.OpData, &o.VectorClock, &o.ServerVersion, &o.CreatedAt) {
			break
		}
		o.DocumentID = dID.String()
		o.OperationID = opID.String()
		o.UserID = uID.String()
		ops = append(ops, o)
	}

	if err := iter.Close(); err != nil {
		return nil, err
	}
	return ops, nil
}

// --- serialization helpers ---

type opDataEnvelope struct {
	BlockID     string               `json:"block_id,omitempty"`
	AfterID     string               `json:"after_id,omitempty"`
	Content     ot.BlockContent      `json:"content,omitempty"`
	NewPosition int                  `json:"new_position,omitempty"`
}

func serializeOpData(op ot.Operation) (string, error) {
	env := opDataEnvelope{
		BlockID:     op.BlockID,
		AfterID:     op.AfterID,
		Content:     op.Content,
		NewPosition: op.NewPosition,
	}
	b, err := json.Marshal(env)
	return string(b), err
}

func deserializeOp(id, userID, opType, opData, vcJSON string, serverVersion int) (ot.Operation, error) {
	var env opDataEnvelope
	if err := json.Unmarshal([]byte(opData), &env); err != nil {
		return ot.Operation{}, err
	}

	var vc crdt.VectorClock
	if vcJSON != "" {
		if err := json.Unmarshal([]byte(vcJSON), &vc); err != nil {
			vc = nil
		}
	}

	return ot.Operation{
		ID:            id,
		Type:          ot.OpType(opType),
		BlockID:       env.BlockID,
		AfterID:       env.AfterID,
		Content:       env.Content,
		NewPosition:   env.NewPosition,
		UserID:        userID,
		VectorClock:   vc,
		ServerVersion: serverVersion,
	}, nil
}
