package store

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/VanshDevChoudhary/synapse/pkg/types"
)

// RedisStore wraps a Redis client for presence and pub/sub operations.
type RedisStore struct {
	client *redis.Client
}

// NewRedisStore connects to Redis at the given URL.
func NewRedisStore(url string) (*RedisStore, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("bad redis url: %w", err)
	}
	client := redis.NewClient(opts)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}
	return &RedisStore{client: client}, nil
}

// Close shuts down the Redis connection.
func (r *RedisStore) Close() error {
	return r.client.Close()
}

func presenceKey(roomID string) string {
	return "presence:" + roomID
}

// SetPresence stores a user's presence in a room hash with a 60s key TTL.
func (r *RedisStore) SetPresence(ctx context.Context, roomID string, data types.PresenceData) error {
	data.UpdatedAt = time.Now().Unix()
	raw, err := json.Marshal(data)
	if err != nil {
		return err
	}
	key := presenceKey(roomID)
	pipe := r.client.Pipeline()
	pipe.HSet(ctx, key, data.UserID, raw)
	pipe.Expire(ctx, key, 10*time.Minute)
	_, err = pipe.Exec(ctx)
	return err
}

// GetPresence returns all presence entries for a room.
func (r *RedisStore) GetPresence(ctx context.Context, roomID string) ([]types.PresenceData, error) {
	result, err := r.client.HGetAll(ctx, presenceKey(roomID)).Result()
	if err != nil {
		return nil, err
	}
	out := make([]types.PresenceData, 0, len(result))
	for _, raw := range result {
		var d types.PresenceData
		if err := json.Unmarshal([]byte(raw), &d); err != nil {
			continue
		}
		out = append(out, d)
	}
	return out, nil
}

// RemovePresence deletes a user from a room's presence hash.
func (r *RedisStore) RemovePresence(ctx context.Context, roomID, userID string) error {
	return r.client.HDel(ctx, presenceKey(roomID), userID).Err()
}

// SweepStale scans all presence keys and removes entries older than maxAge.
// Returns a map of roomID → removed userIDs.
func (r *RedisStore) SweepStale(ctx context.Context, maxAge time.Duration) (map[string][]string, error) {
	removed := make(map[string][]string)
	cutoff := time.Now().Add(-maxAge).Unix()

	var cursor uint64
	for {
		keys, next, err := r.client.Scan(ctx, cursor, "presence:*", 100).Result()
		if err != nil {
			return removed, err
		}
		for _, key := range keys {
			entries, err := r.client.HGetAll(ctx, key).Result()
			if err != nil {
				slog.Warn("sweep hgetall error", "key", key, "err", err)
				continue
			}
			for uid, raw := range entries {
				var d types.PresenceData
				if err := json.Unmarshal([]byte(raw), &d); err != nil {
					r.client.HDel(ctx, key, uid)
					continue
				}
				if d.UpdatedAt < cutoff {
					r.client.HDel(ctx, key, uid)
					roomID := key[len("presence:"):]
					removed[roomID] = append(removed[roomID], uid)
				}
			}
		}
		cursor = next
		if cursor == 0 {
			break
		}
	}
	return removed, nil
}
