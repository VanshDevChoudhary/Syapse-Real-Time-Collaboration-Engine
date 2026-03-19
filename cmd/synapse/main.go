package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/VanshDevChoudhary/synapse/internal/api"
	"github.com/VanshDevChoudhary/synapse/internal/auth"
	"github.com/VanshDevChoudhary/synapse/internal/config"
	"github.com/VanshDevChoudhary/synapse/internal/ot"
	"github.com/VanshDevChoudhary/synapse/internal/store"
	"github.com/VanshDevChoudhary/synapse/internal/ws"
)

func main() {
	cfg := config.Load()

	logger := setupLogger(cfg.LogLevel, cfg.LogFormat)
	slog.SetDefault(logger)

	if cfg.JWTSecret == "" {
		slog.Error("JWT_SECRET is required")
		os.Exit(1)
	}

	session, err := store.NewSession(cfg.ScyllaHosts, cfg.ScyllaKeyspace)
	if err != nil {
		slog.Error("scylladb connection failed", "err", err)
		os.Exit(1)
	}
	defer session.Close()
	slog.Info("connected to scylladb")

	users := store.NewUserStore(session)
	tokens := store.NewRefreshTokenStore(session)
	channels := store.NewChannelStore(session)
	messages := store.NewMessageStore(session)
	docs := store.NewDocumentStore(session)

	otEngine := ot.NewEngine(docs)

	rds, err := store.NewRedisStore(cfg.RedisURL)
	if err != nil {
		slog.Error("redis connection failed", "err", err)
		os.Exit(1)
	}
	defer rds.Close()
	slog.Info("connected to redis")

	tokenCfg := auth.TokenConfig{
		Secret:     cfg.JWTSecret,
		AccessTTL:  cfg.JWTAccessTTL,
		RefreshTTL: cfg.JWTRefreshTTL,
	}

	hub := ws.NewHub(channels, messages, docs, otEngine, rds, cfg.P2PThreshold)
	go hub.Run()
	go hub.RunPresenceCleanup(10*time.Second, 30*time.Second)

	handler := api.NewRouter(users, tokens, channels, messages, docs, hub, tokenCfg, cfg.CORSOrigin)

	srv := &http.Server{
		Addr:         ":" + cfg.Port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	go func() {
		slog.Info("starting server", "port", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}

func setupLogger(level, format string) *slog.Logger {
	var lvl slog.Level
	switch level {
	case "debug":
		lvl = slog.LevelDebug
	case "warn":
		lvl = slog.LevelWarn
	case "error":
		lvl = slog.LevelError
	default:
		lvl = slog.LevelInfo
	}

	opts := &slog.HandlerOptions{Level: lvl}

	if format == "json" {
		return slog.New(slog.NewJSONHandler(os.Stdout, opts))
	}
	return slog.New(slog.NewTextHandler(os.Stdout, opts))
}
