package types

import (
	"time"
)

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	AvatarURL    string    `json:"avatar_url,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
}

type Channel struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	CreatedBy   string    `json:"created_by"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ChannelMember struct {
	ChannelID string    `json:"channel_id"`
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	Role      string    `json:"role"`
	JoinedAt  time.Time `json:"joined_at"`
}

type Message struct {
	ChannelID string    `json:"channel_id"`
	MessageID string    `json:"message_id"`
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

type Document struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	ChannelID string    `json:"channel_id"`
	CreatedBy string    `json:"created_by"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type DocumentBlock struct {
	DocumentID string    `json:"document_id"`
	BlockID    string    `json:"block_id"`
	Type       string    `json:"type"`
	Content    string    `json:"content"`
	Position   int       `json:"position"`
	Version    int       `json:"version"`
	UpdatedBy  string    `json:"updated_by,omitempty"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type DocumentOperation struct {
	DocumentID    string    `json:"document_id"`
	OperationID   string    `json:"operation_id"`
	UserID        string    `json:"user_id"`
	OpType        string    `json:"op_type"`
	OpData        string    `json:"op_data"`
	VectorClock   string    `json:"vector_clock"`
	ServerVersion int       `json:"server_version"`
	CreatedAt     time.Time `json:"created_at"`
}

type ConflictMarker struct {
	DocumentID string    `json:"document_id"`
	ConflictID string    `json:"conflict_id"`
	BlockID    string    `json:"block_id"`
	VersionA   string    `json:"version_a"`
	VersionB   string    `json:"version_b"`
	UserA      string    `json:"user_a"`
	UserB      string    `json:"user_b"`
	Resolved   bool      `json:"resolved"`
	ResolvedBy string    `json:"resolved_by,omitempty"`
	Resolution string    `json:"resolution,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

type CursorPosition struct {
	BlockID string `json:"block_id"`
	Offset  int    `json:"offset"`
}

type SelectionSpan struct {
	Start CursorPosition `json:"start"`
	End   CursorPosition `json:"end"`
}

// PresenceData is the serialized form stored in Redis and sent over the wire.
type PresenceData struct {
	UserID    string         `json:"user_id"`
	Username  string         `json:"username"`
	Cursor    CursorPosition `json:"cursor"`
	Selection *SelectionSpan `json:"selection,omitempty"`
	Typing    bool           `json:"typing"`
	UpdatedAt int64          `json:"updated_at"`
}
