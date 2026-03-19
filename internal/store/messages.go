package store

import (
	"context"
	"time"

	"github.com/gocql/gocql"
	"github.com/VanshDevChoudhary/synapse/pkg/types"
)

// MessageStore handles message persistence with time-series ordering.
type MessageStore struct {
	session *gocql.Session
}

// NewMessageStore returns a store backed by the given session.
func NewMessageStore(session *gocql.Session) *MessageStore {
	return &MessageStore{session: session}
}

// InsertMessage persists a chat message and returns it with a generated timeuuid.
func (s *MessageStore) InsertMessage(ctx context.Context, channelID, userID, username, content string) (*types.Message, error) {
	chUUID, err := gocql.ParseUUID(channelID)
	if err != nil {
		return nil, err
	}
	uUUID, err := gocql.ParseUUID(userID)
	if err != nil {
		return nil, err
	}

	msgID := gocql.TimeUUID()
	now := time.Now()

	if err := s.session.Query(
		"INSERT INTO messages (channel_id, message_id, user_id, username, content, created_at) VALUES (?, ?, ?, ?, ?, ?)",
		chUUID, msgID, uUUID, username, content, now,
	).WithContext(ctx).Exec(); err != nil {
		return nil, err
	}

	return &types.Message{
		ChannelID: channelID,
		MessageID: msgID.String(),
		UserID:    userID,
		Username:  username,
		Content:   content,
		CreatedAt: now,
	}, nil
}

// GetMessages returns paginated messages for a channel, newest first.
func (s *MessageStore) GetMessages(ctx context.Context, channelID string, limit int, beforeCursor string) ([]*types.Message, error) {
	chUUID, err := gocql.ParseUUID(channelID)
	if err != nil {
		return nil, err
	}

	if limit <= 0 || limit > 100 {
		limit = 50
	}

	var query *gocql.Query
	if beforeCursor != "" {
		cursorUUID, err := gocql.ParseUUID(beforeCursor)
		if err != nil {
			return nil, err
		}
		query = s.session.Query(
			"SELECT channel_id, message_id, user_id, username, content, created_at FROM messages WHERE channel_id = ? AND message_id < ? ORDER BY message_id DESC LIMIT ?",
			chUUID, cursorUUID, limit,
		)
	} else {
		query = s.session.Query(
			"SELECT channel_id, message_id, user_id, username, content, created_at FROM messages WHERE channel_id = ? ORDER BY message_id DESC LIMIT ?",
			chUUID, limit,
		)
	}

	iter := query.WithContext(ctx).Iter()

	var messages []*types.Message
	var mChID, msgID, uID gocql.UUID

	for {
		var m types.Message
		if !iter.Scan(&mChID, &msgID, &uID, &m.Username, &m.Content, &m.CreatedAt) {
			break
		}
		m.ChannelID = mChID.String()
		m.MessageID = msgID.String()
		m.UserID = uID.String()
		messages = append(messages, &m)
	}

	if err := iter.Close(); err != nil {
		return nil, err
	}
	return messages, nil
}
