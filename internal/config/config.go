package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all environment-driven configuration.
type Config struct {
	Port           string
	ScyllaHosts    string
	ScyllaKeyspace string
	RedisURL       string
	JWTSecret      string
	JWTAccessTTL   time.Duration
	JWTRefreshTTL  time.Duration
	P2PThreshold   int
	LogLevel       string
	LogFormat      string
	CORSOrigin     string
}

// Load reads configuration from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		Port:           envOr("PORT", "8080"),
		ScyllaHosts:    envOr("SCYLLA_HOSTS", "localhost:9042"),
		ScyllaKeyspace: envOr("SCYLLA_KEYSPACE", "synapse"),
		RedisURL:       envOr("REDIS_URL", "redis://localhost:6379"),
		JWTSecret:      os.Getenv("JWT_SECRET"),
		JWTAccessTTL:   parseDuration(envOr("JWT_ACCESS_TTL", "15m")),
		JWTRefreshTTL:  parseDuration(envOr("JWT_REFRESH_TTL", "168h")),
		P2PThreshold:   parseInt(envOr("P2P_THRESHOLD", "50"), 50),
		LogLevel:       envOr("LOG_LEVEL", "info"),
		LogFormat:      envOr("LOG_FORMAT", "text"),
		CORSOrigin:     envOr("CORS_ORIGIN", "http://localhost:5173"),
	}
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func parseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 15 * time.Minute
	}
	return d
}

func parseInt(s string, fallback int) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return fallback
	}
	return n
}
