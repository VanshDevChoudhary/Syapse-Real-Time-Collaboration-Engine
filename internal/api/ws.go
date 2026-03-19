package api

import (
	"log/slog"
	"net/http"

	"github.com/gorilla/websocket"
	"github.com/VanshDevChoudhary/synapse/internal/auth"
	ws "github.com/VanshDevChoudhary/synapse/internal/ws"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  4096,
	WriteBufferSize: 4096,
	CheckOrigin: func(r *http.Request) bool {
		return true // CORS handled at middleware level
	},
}

// HandleWebSocket authenticates via query param and upgrades the connection.
func HandleWebSocket(hub *ws.Hub, tokenCfg auth.TokenConfig) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := r.URL.Query().Get("token")
		if token == "" {
			http.Error(w, `{"error":"missing token"}`, http.StatusUnauthorized)
			return
		}

		claims, err := auth.ValidateAccessToken(tokenCfg, token)
		if err != nil {
			http.Error(w, `{"error":"invalid token"}`, http.StatusUnauthorized)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			slog.Error("ws upgrade failed", "err", err)
			return
		}

		client := ws.NewClient(hub, conn, claims.UserID, claims.Username)
		hub.Register(client)

		go client.ReadPump()
		go client.WritePump()
	}
}
