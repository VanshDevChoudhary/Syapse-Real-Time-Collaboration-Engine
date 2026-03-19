package store

import (
	"context"
	"errors"
	"time"

	"github.com/gocql/gocql"
	"github.com/VanshDevChoudhary/synapse/pkg/types"
)

var (
	ErrChannelNotFound = errors.New("channel not found")
	ErrAlreadyMember   = errors.New("already a member")
)

// ChannelStore handles channel and membership persistence.
type ChannelStore struct {
	session *gocql.Session
}

// NewChannelStore returns a store backed by the given session.
func NewChannelStore(session *gocql.Session) *ChannelStore {
	return &ChannelStore{session: session}
}

// CreateChannel inserts a new channel and returns it with generated ID.
func (s *ChannelStore) CreateChannel(ctx context.Context, name, description, createdBy string) (*types.Channel, error) {
	id, _ := gocql.RandomUUID()
	creatorUUID, err := gocql.ParseUUID(createdBy)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	ch := &types.Channel{
		ID:          id.String(),
		Name:        name,
		Description: description,
		CreatedBy:   createdBy,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := s.session.Query(
		"INSERT INTO channels (id, name, description, created_by, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)",
		id, name, description, creatorUUID, now, now,
	).WithContext(ctx).Exec(); err != nil {
		return nil, err
	}

	return ch, nil
}

// GetChannel fetches a channel by ID.
func (s *ChannelStore) GetChannel(ctx context.Context, id string) (*types.Channel, error) {
	uid, err := gocql.ParseUUID(id)
	if err != nil {
		return nil, ErrChannelNotFound
	}

	var (
		ch        types.Channel
		scannedID gocql.UUID
		creator   gocql.UUID
	)

	err = s.session.Query(
		"SELECT id, name, description, created_by, created_at, updated_at FROM channels WHERE id = ?", uid,
	).WithContext(ctx).Scan(&scannedID, &ch.Name, &ch.Description, &creator, &ch.CreatedAt, &ch.UpdatedAt)
	if err != nil {
		if err == gocql.ErrNotFound {
			return nil, ErrChannelNotFound
		}
		return nil, err
	}

	ch.ID = scannedID.String()
	ch.CreatedBy = creator.String()
	return &ch, nil
}

// ListChannelsByUser returns all channels a user has joined.
func (s *ChannelStore) ListChannelsByUser(ctx context.Context, userID string) ([]types.Channel, error) {
	uid, err := gocql.ParseUUID(userID)
	if err != nil {
		return nil, err
	}

	iter := s.session.Query(
		"SELECT channel_id, channel_name FROM channels_by_user WHERE user_id = ?", uid,
	).WithContext(ctx).Iter()

	var channels []types.Channel
	var chID gocql.UUID
	var name string

	for iter.Scan(&chID, &name) {
		channels = append(channels, types.Channel{
			ID:   chID.String(),
			Name: name,
		})
	}

	if err := iter.Close(); err != nil {
		return nil, err
	}
	return channels, nil
}

// AddMember adds a user to a channel, writing to both tables.
func (s *ChannelStore) AddMember(ctx context.Context, channelID, userID, username, role string) error {
	chUUID, err := gocql.ParseUUID(channelID)
	if err != nil {
		return err
	}
	uUUID, err := gocql.ParseUUID(userID)
	if err != nil {
		return err
	}

	ch, err := s.GetChannel(ctx, channelID)
	if err != nil {
		return err
	}

	now := time.Now()

	if err := s.session.Query(
		"INSERT INTO channel_members (channel_id, user_id, username, role, joined_at) VALUES (?, ?, ?, ?, ?)",
		chUUID, uUUID, username, role, now,
	).WithContext(ctx).Exec(); err != nil {
		return err
	}

	if err := s.session.Query(
		"INSERT INTO channels_by_user (user_id, channel_id, channel_name, joined_at) VALUES (?, ?, ?, ?)",
		uUUID, chUUID, ch.Name, now,
	).WithContext(ctx).Exec(); err != nil {
		return err
	}

	return nil
}

// RemoveMember removes a user from a channel.
func (s *ChannelStore) RemoveMember(ctx context.Context, channelID, userID string) error {
	chUUID, err := gocql.ParseUUID(channelID)
	if err != nil {
		return err
	}
	uUUID, err := gocql.ParseUUID(userID)
	if err != nil {
		return err
	}

	if err := s.session.Query(
		"DELETE FROM channel_members WHERE channel_id = ? AND user_id = ?", chUUID, uUUID,
	).WithContext(ctx).Exec(); err != nil {
		return err
	}

	return s.session.Query(
		"DELETE FROM channels_by_user WHERE user_id = ? AND channel_id = ?", uUUID, chUUID,
	).WithContext(ctx).Exec()
}

// ListMembers returns all members of a channel.
func (s *ChannelStore) ListMembers(ctx context.Context, channelID string) ([]types.ChannelMember, error) {
	chUUID, err := gocql.ParseUUID(channelID)
	if err != nil {
		return nil, err
	}

	iter := s.session.Query(
		"SELECT channel_id, user_id, username, role, joined_at FROM channel_members WHERE channel_id = ?", chUUID,
	).WithContext(ctx).Iter()

	var members []types.ChannelMember
	var chID, uID gocql.UUID
	var m types.ChannelMember

	for iter.Scan(&chID, &uID, &m.Username, &m.Role, &m.JoinedAt) {
		m.ChannelID = chID.String()
		m.UserID = uID.String()
		members = append(members, m)
	}

	if err := iter.Close(); err != nil {
		return nil, err
	}
	return members, nil
}

// IsMember checks whether a user belongs to a channel.
func (s *ChannelStore) IsMember(ctx context.Context, channelID, userID string) (bool, error) {
	chUUID, err := gocql.ParseUUID(channelID)
	if err != nil {
		return false, err
	}
	uUUID, err := gocql.ParseUUID(userID)
	if err != nil {
		return false, err
	}

	var dummy gocql.UUID
	err = s.session.Query(
		"SELECT user_id FROM channel_members WHERE channel_id = ? AND user_id = ?", chUUID, uUUID,
	).WithContext(ctx).Scan(&dummy)

	if err == gocql.ErrNotFound {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}
