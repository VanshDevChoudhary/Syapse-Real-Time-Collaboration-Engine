package store

import (
	"context"
	"errors"
	"time"

	"github.com/gocql/gocql"
)

var ErrRefreshTokenNotFound = errors.New("refresh token not found")

// RefreshToken represents a stored hashed refresh token.
type RefreshToken struct {
	TokenHash string
	UserID    string
	ExpiresAt time.Time
	CreatedAt time.Time
}

// RefreshTokenStore handles refresh token persistence in ScyllaDB.
type RefreshTokenStore struct {
	session *gocql.Session
}

// NewRefreshTokenStore returns a store backed by the given session.
func NewRefreshTokenStore(session *gocql.Session) *RefreshTokenStore {
	return &RefreshTokenStore{session: session}
}

// StoreRefreshToken inserts a hashed token with a CQL TTL matching its expiry.
func (s *RefreshTokenStore) StoreRefreshToken(ctx context.Context, hash, userID string, expiresAt time.Time) error {
	ttl := int(time.Until(expiresAt).Seconds())
	if ttl <= 0 {
		return errors.New("token already expired")
	}

	uid, err := gocql.ParseUUID(userID)
	if err != nil {
		return err
	}

	return s.session.Query(
		"INSERT INTO refresh_tokens (token_hash, user_id, expires_at, created_at) VALUES (?, ?, ?, toTimestamp(now())) USING TTL ?",
		hash, uid, expiresAt, ttl,
	).WithContext(ctx).Exec()
}

// GetRefreshToken retrieves a token by its hash, returns error if expired or missing.
func (s *RefreshTokenStore) GetRefreshToken(ctx context.Context, hash string) (*RefreshToken, error) {
	var (
		rt  RefreshToken
		uid gocql.UUID
	)
	err := s.session.Query(
		"SELECT token_hash, user_id, expires_at, created_at FROM refresh_tokens WHERE token_hash = ?", hash,
	).WithContext(ctx).Scan(&rt.TokenHash, &uid, &rt.ExpiresAt, &rt.CreatedAt)
	if err != nil {
		if err == gocql.ErrNotFound {
			return nil, ErrRefreshTokenNotFound
		}
		return nil, err
	}
	rt.UserID = uid.String()

	if time.Now().After(rt.ExpiresAt) {
		return nil, ErrRefreshTokenNotFound
	}
	return &rt, nil
}

// DeleteRefreshToken removes a token by its hash.
func (s *RefreshTokenStore) DeleteRefreshToken(ctx context.Context, hash string) error {
	return s.session.Query(
		"DELETE FROM refresh_tokens WHERE token_hash = ?", hash,
	).WithContext(ctx).Exec()
}
