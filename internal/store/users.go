package store

import (
	"context"
	"errors"

	"github.com/gocql/gocql"
	"github.com/VanshDevChoudhary/synapse/pkg/types"
)

var (
	ErrUserExists   = errors.New("user already exists")
	ErrUserNotFound = errors.New("user not found")
)

// UserStore handles user persistence in ScyllaDB.
type UserStore struct {
	session *gocql.Session
}

// NewUserStore returns a store backed by the given session.
func NewUserStore(session *gocql.Session) *UserStore {
	return &UserStore{session: session}
}

// CreateUser inserts a new user into both users and users_by_email tables.
func (s *UserStore) CreateUser(ctx context.Context, user *types.User) error {
	var existing gocql.UUID
	err := s.session.Query("SELECT user_id FROM users_by_email WHERE email = ?", user.Email).
		WithContext(ctx).Scan(&existing)
	if err == nil {
		return ErrUserExists
	}
	if err != gocql.ErrNotFound {
		return err
	}

	id, err := gocql.RandomUUID()
	if err != nil {
		return err
	}
	user.ID = id.String()

	if err := s.session.Query(
		"INSERT INTO users (id, email, username, password_hash, avatar_url, created_at) VALUES (?, ?, ?, ?, ?, toTimestamp(now()))",
		id, user.Email, user.Username, user.PasswordHash, user.AvatarURL,
	).WithContext(ctx).Exec(); err != nil {
		return err
	}

	if err := s.session.Query(
		"INSERT INTO users_by_email (email, user_id) VALUES (?, ?)",
		user.Email, id,
	).WithContext(ctx).Exec(); err != nil {
		return err
	}

	return nil
}

// GetUserByEmail looks up a user by email using the denormalized lookup table.
func (s *UserStore) GetUserByEmail(ctx context.Context, email string) (*types.User, error) {
	var userID gocql.UUID
	err := s.session.Query("SELECT user_id FROM users_by_email WHERE email = ?", email).
		WithContext(ctx).Scan(&userID)
	if err != nil {
		if err == gocql.ErrNotFound {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return s.GetUserByID(ctx, userID.String())
}

// GetUserByID fetches a user by UUID.
func (s *UserStore) GetUserByID(ctx context.Context, id string) (*types.User, error) {
	uid, err := gocql.ParseUUID(id)
	if err != nil {
		return nil, ErrUserNotFound
	}

	var (
		u         types.User
		scannedID gocql.UUID
	)
	err = s.session.Query(
		"SELECT id, email, username, password_hash, avatar_url, created_at FROM users WHERE id = ?", uid,
	).WithContext(ctx).Scan(&scannedID, &u.Email, &u.Username, &u.PasswordHash, &u.AvatarURL, &u.CreatedAt)
	if err != nil {
		if err == gocql.ErrNotFound {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	u.ID = scannedID.String()
	return &u, nil
}
