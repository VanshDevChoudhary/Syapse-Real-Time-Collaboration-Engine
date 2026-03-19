package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"

	"github.com/VanshDevChoudhary/synapse/internal/store"
	"github.com/VanshDevChoudhary/synapse/pkg/types"
)

// ChannelHandler serves channel REST endpoints.
type ChannelHandler struct {
	channels *store.ChannelStore
	messages *store.MessageStore
}

// NewChannelHandler wires up the channel handler.
func NewChannelHandler(channels *store.ChannelStore, messages *store.MessageStore) *ChannelHandler {
	return &ChannelHandler{channels: channels, messages: messages}
}

type createChannelRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// ListChannels returns channels the authenticated user belongs to.
func (h *ChannelHandler) ListChannels(w http.ResponseWriter, r *http.Request) {
	claims := UserFromContext(r.Context())
	channels, err := h.channels.ListChannelsByUser(r.Context(), claims.UserID)
	if err != nil {
		slog.Error("list channels failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong"})
		return
	}
	if channels == nil {
		channels = []types.Channel{}
	}
	writeJSON(w, http.StatusOK, channels)
}

// CreateChannel creates a channel and auto-joins the creator.
func (h *ChannelHandler) CreateChannel(w http.ResponseWriter, r *http.Request) {
	claims := UserFromContext(r.Context())

	var req createChannelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "channel name required"})
		return
	}

	ch, err := h.channels.CreateChannel(r.Context(), req.Name, req.Description, claims.UserID)
	if err != nil {
		slog.Error("create channel failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong"})
		return
	}

	if err := h.channels.AddMember(r.Context(), ch.ID, claims.UserID, claims.Username, "owner"); err != nil {
		slog.Error("auto-join failed", "err", err)
	}

	writeJSON(w, http.StatusCreated, ch)
}

// JoinChannel adds the authenticated user to a channel.
func (h *ChannelHandler) JoinChannel(w http.ResponseWriter, r *http.Request) {
	claims := UserFromContext(r.Context())
	channelID := r.PathValue("id")

	if _, err := h.channels.GetChannel(r.Context(), channelID); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "channel not found"})
		return
	}

	already, _ := h.channels.IsMember(r.Context(), channelID, claims.UserID)
	if already {
		writeJSON(w, http.StatusOK, map[string]string{"status": "already joined"})
		return
	}

	if err := h.channels.AddMember(r.Context(), channelID, claims.UserID, claims.Username, "member"); err != nil {
		slog.Error("join channel failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "joined"})
}

// GetMessages returns paginated message history for a channel.
func (h *ChannelHandler) GetMessages(w http.ResponseWriter, r *http.Request) {
	channelID := r.PathValue("id")
	before := r.URL.Query().Get("before")

	msgs, err := h.messages.GetMessages(r.Context(), channelID, 50, before)
	if err != nil {
		slog.Error("get messages failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong"})
		return
	}

	if msgs == nil {
		writeJSON(w, http.StatusOK, []*types.Message{})
		return
	}
	writeJSON(w, http.StatusOK, msgs)
}

// ListMembers returns all members of a channel.
func (h *ChannelHandler) ListMembers(w http.ResponseWriter, r *http.Request) {
	channelID := r.PathValue("id")

	members, err := h.channels.ListMembers(r.Context(), channelID)
	if err != nil {
		slog.Error("list members failed", "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "something went wrong"})
		return
	}

	if members == nil {
		writeJSON(w, http.StatusOK, []types.ChannelMember{})
		return
	}
	writeJSON(w, http.StatusOK, members)
}
