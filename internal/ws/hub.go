package ws

import (
	"context"
	"encoding/json"
	"log/slog"

	"github.com/shivang-goliyan/synapse/internal/store"
)

type clientMessage struct {
	client *Client
	data   []byte
}

// Hub maintains active clients and routes messages between rooms.
type Hub struct {
	clients    map[*Client]bool
	rooms      map[string]map[*Client]bool
	register   chan *Client
	unregister chan *Client
	incoming   chan clientMessage
	channels   *store.ChannelStore
	messages   *store.MessageStore
}

// NewHub creates a hub wired to the persistence layer.
func NewHub(channels *store.ChannelStore, messages *store.MessageStore) *Hub {
	return &Hub{
		clients:    make(map[*Client]bool),
		rooms:      make(map[string]map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
		incoming:   make(chan clientMessage, 256),
		channels:   channels,
		messages:   messages,
	}
}

// Run starts the hub event loop. Should be called as a goroutine.
func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
			slog.Debug("client connected", "user", client.userID)

		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				for roomID := range client.rooms {
					h.removeFromRoom(client, roomID)
				}
				delete(h.clients, client)
				close(client.send)
				slog.Debug("client disconnected", "user", client.userID)
			}

		case cm := <-h.incoming:
			h.handleMessage(cm.client, cm.data)
		}
	}
}

// Register queues a client for registration.
func (h *Hub) Register(client *Client) {
	h.register <- client
}

// RoomCount returns the number of connected clients in a room.
func (h *Hub) RoomCount(roomID string) int {
	if room, ok := h.rooms[roomID]; ok {
		return len(room)
	}
	return 0
}

func (h *Hub) joinRoom(client *Client, roomID string) {
	if _, ok := h.rooms[roomID]; !ok {
		h.rooms[roomID] = make(map[*Client]bool)
	}
	h.rooms[roomID][client] = true
	client.rooms[roomID] = true
}

func (h *Hub) removeFromRoom(client *Client, roomID string) {
	if room, ok := h.rooms[roomID]; ok {
		delete(room, client)
		if len(room) == 0 {
			delete(h.rooms, roomID)
		}
	}
	delete(client.rooms, roomID)
}

func (h *Hub) broadcastToRoom(roomID string, data []byte, exclude *Client) {
	room, ok := h.rooms[roomID]
	if !ok {
		return
	}
	for client := range room {
		if client == exclude {
			continue
		}
		select {
		case client.send <- data:
		default:
			slog.Warn("dropping message for slow client", "user", client.userID)
		}
	}
}

func (h *Hub) handleMessage(client *Client, data []byte) {
	msg, err := UnmarshalMessage(data)
	if err != nil {
		h.sendError(client, "malformed message")
		return
	}

	switch msg.Type {
	case TypeChannelJoin:
		h.handleJoin(client, msg.Payload)
	case TypeChannelLeave:
		h.handleLeave(client, msg.Payload)
	case TypeChannelMessage:
		h.handleChat(client, msg.Payload)
	case TypeChannelTyping:
		h.handleTyping(client, msg.Payload)
	default:
		h.sendError(client, "unknown message type: "+msg.Type)
	}
}

func (h *Hub) handleJoin(client *Client, raw json.RawMessage) {
	var p JoinPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		h.sendError(client, "invalid join payload")
		return
	}

	ok, err := h.channels.IsMember(context.Background(), p.ChannelID, client.userID)
	if err != nil || !ok {
		h.sendError(client, "not a member of this channel")
		return
	}

	h.joinRoom(client, p.ChannelID)

	msgs, err := h.messages.GetMessages(context.Background(), p.ChannelID, 50, "")
	if err != nil {
		slog.Error("failed to load history", "channel", p.ChannelID, "err", err)
		return
	}

	items := make([]MessageBroadcast, len(msgs))
	for i, m := range msgs {
		items[i] = MessageBroadcast{
			ChannelID: m.ChannelID,
			MessageID: m.MessageID,
			UserID:    m.UserID,
			Username:  m.Username,
			Content:   m.Content,
			CreatedAt: m.CreatedAt.Format("2006-01-02T15:04:05Z"),
		}
	}

	resp, _ := MarshalMessage(TypeChannelHistory, HistoryResponse{
		ChannelID: p.ChannelID,
		Messages:  items,
		HasMore:   len(msgs) == 50,
	})
	client.send <- resp
}

func (h *Hub) handleLeave(client *Client, raw json.RawMessage) {
	var p LeavePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return
	}
	h.removeFromRoom(client, p.ChannelID)
}

func (h *Hub) handleChat(client *Client, raw json.RawMessage) {
	var p ChatPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		h.sendError(client, "invalid message payload")
		return
	}

	if p.Content == "" || p.ChannelID == "" {
		return
	}

	if !client.rooms[p.ChannelID] {
		h.sendError(client, "join channel first")
		return
	}

	msg, err := h.messages.InsertMessage(context.Background(), p.ChannelID, client.userID, client.username, p.Content)
	if err != nil {
		slog.Error("failed to persist message", "err", err)
		h.sendError(client, "failed to send message")
		return
	}

	broadcast := MessageBroadcast{
		ChannelID: msg.ChannelID,
		MessageID: msg.MessageID,
		UserID:    msg.UserID,
		Username:  msg.Username,
		Content:   msg.Content,
		CreatedAt: msg.CreatedAt.Format("2006-01-02T15:04:05Z"),
	}

	data, _ := MarshalMessage(TypeChannelMessage, broadcast)
	h.broadcastToRoom(p.ChannelID, data, nil)
}

func (h *Hub) handleTyping(client *Client, raw json.RawMessage) {
	var p TypingPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return
	}
	p.Username = client.username

	data, _ := MarshalMessage(TypeChannelTyping, p)
	h.broadcastToRoom(p.ChannelID, data, client)
}

func (h *Hub) sendError(client *Client, message string) {
	data, _ := MarshalMessage(TypeError, ErrorPayload{Message: message})
	client.send <- data
}
