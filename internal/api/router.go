package api

import (
	"encoding/json"
	"net/http"

	"github.com/VanshDevChoudhary/synapse/internal/auth"
	"github.com/VanshDevChoudhary/synapse/internal/store"
	"github.com/VanshDevChoudhary/synapse/internal/ws"
)

// NewRouter builds the HTTP handler with all routes and global middleware.
func NewRouter(
	users *store.UserStore,
	tokens *store.RefreshTokenStore,
	channels *store.ChannelStore,
	messages *store.MessageStore,
	docs *store.DocumentStore,
	hub *ws.Hub,
	tokenCfg auth.TokenConfig,
	corsOrigin string,
) http.Handler {
	mux := http.NewServeMux()

	authHandler := NewAuthHandler(users, tokens, tokenCfg)
	channelHandler := NewChannelHandler(channels, messages)
	docHandler := NewDocumentHandler(docs, channels)
	authMW := func(h http.HandlerFunc) http.Handler {
		return AuthMiddleware(tokenCfg, http.HandlerFunc(h))
	}

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	// Auth (public)
	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", authHandler.Refresh)

	// Protected: current user
	mux.Handle("GET /api/v1/me", authMW(func(w http.ResponseWriter, r *http.Request) {
		claims := UserFromContext(r.Context())
		if claims == nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "not authenticated"})
			return
		}
		user, err := users.GetUserByID(r.Context(), claims.UserID)
		if err != nil {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
			return
		}
		writeJSON(w, http.StatusOK, user)
	}))

	// Channels (protected)
	mux.Handle("GET /api/v1/channels", authMW(channelHandler.ListChannels))
	mux.Handle("POST /api/v1/channels", authMW(channelHandler.CreateChannel))
	mux.Handle("POST /api/v1/channels/{id}/join", authMW(channelHandler.JoinChannel))
	mux.Handle("GET /api/v1/channels/{id}/messages", authMW(channelHandler.GetMessages))
	mux.Handle("GET /api/v1/channels/{id}/members", authMW(channelHandler.ListMembers))
	mux.Handle("GET /api/v1/channels/{id}/documents", authMW(docHandler.ListDocuments))

	// Documents (protected)
	mux.Handle("POST /api/v1/documents", authMW(docHandler.CreateDocument))
	mux.Handle("GET /api/v1/documents/{id}", authMW(docHandler.GetDocument))
	mux.Handle("GET /api/v1/documents/{id}/operations", authMW(docHandler.GetOperations))
	mux.Handle("POST /api/v1/documents/{id}/conflicts/{cid}/resolve", authMW(docHandler.ResolveConflict))

	// WebSocket (auth via query param)
	mux.HandleFunc("GET /ws", HandleWebSocket(hub, tokenCfg))

	var handler http.Handler = mux
	handler = LoggingMiddleware(handler)
	handler = CORSMiddleware(corsOrigin, handler)

	return handler
}
