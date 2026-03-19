package ws

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/VanshDevChoudhary/synapse/internal/crdt"
	"github.com/VanshDevChoudhary/synapse/internal/ot"
	"github.com/VanshDevChoudhary/synapse/internal/store"
	"github.com/VanshDevChoudhary/synapse/pkg/types"
)

type clientMessage struct {
	client *Client
	data   []byte
}

// Hub maintains active clients and routes messages between rooms.
type Hub struct {
	clients      map[*Client]bool
	rooms        map[string]map[*Client]bool
	register     chan *Client
	unregister   chan *Client
	incoming     chan clientMessage
	channels     *store.ChannelStore
	messages     *store.MessageStore
	docs         *store.DocumentStore
	otEngine     *ot.Engine
	redis        *store.RedisStore
	p2pThreshold int
}

// NewHub creates a hub wired to the persistence layer.
func NewHub(channels *store.ChannelStore, messages *store.MessageStore, docs *store.DocumentStore, otEngine *ot.Engine, redis *store.RedisStore, p2pThreshold int) *Hub {
	return &Hub{
		clients:      make(map[*Client]bool),
		rooms:        make(map[string]map[*Client]bool),
		register:     make(chan *Client),
		unregister:   make(chan *Client),
		incoming:     make(chan clientMessage, 256),
		channels:     channels,
		messages:     messages,
		docs:         docs,
		otEngine:     otEngine,
		redis:        redis,
		p2pThreshold: p2pThreshold,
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
					h.clearPresence(client, roomID)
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

// RunPresenceCleanup sweeps stale presence entries on an interval.
// Should be called as a goroutine.
func (h *Hub) RunPresenceCleanup(interval, maxAge time.Duration) {
	if h.redis == nil {
		return
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		ctx := context.Background()
		removed, err := h.redis.SweepStale(ctx, maxAge)
		if err != nil {
			slog.Error("presence sweep failed", "err", err)
			continue
		}
		for roomID, userIDs := range removed {
			for _, uid := range userIDs {
				data, _ := MarshalMessage(TypePresenceLeave, PresenceLeavePayload{
					RoomID: roomID,
					UserID: uid,
				})
				h.broadcastToRoom(roomID, data, nil)
			}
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

	if h.p2pThreshold > 0 && len(h.rooms[roomID]) >= h.p2pThreshold {
		h.sendNegotiateP2P(roomID)
	}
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
	case TypeDocumentJoin:
		h.handleDocJoin(client, msg.Payload)
	case TypeDocumentLeave:
		h.handleDocLeave(client, msg.Payload)
	case TypeDocumentOperation:
		h.handleDocOp(client, msg.Payload)
	case TypePresenceUpdate:
		h.handlePresenceUpdate(client, msg.Payload)
	case TypeWebRTCOffer:
		h.handleWebRTCOffer(client, msg.Payload)
	case TypeWebRTCAnswer:
		h.handleWebRTCAnswer(client, msg.Payload)
	case TypeWebRTCICE:
		h.handleWebRTCICE(client, msg.Payload)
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

	h.initPresence(client, p.ChannelID)
}

func (h *Hub) handleLeave(client *Client, raw json.RawMessage) {
	var p LeavePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return
	}
	h.clearPresence(client, p.ChannelID)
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

func (h *Hub) handleDocJoin(client *Client, raw json.RawMessage) {
	var p DocumentJoinPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		h.sendError(client, "invalid document join payload")
		return
	}

	ctx := context.Background()
	doc, err := h.docs.GetDocument(ctx, p.DocumentID)
	if err != nil {
		h.sendError(client, "document not found")
		return
	}

	roomID := "doc:" + p.DocumentID
	h.joinRoom(client, roomID)

	blocks, err := h.docs.GetBlocks(ctx, p.DocumentID)
	if err != nil {
		slog.Error("failed to load blocks", "doc", p.DocumentID, "err", err)
		blocks = []types.DocumentBlock{}
	}
	if blocks == nil {
		blocks = []types.DocumentBlock{}
	}

	conflicts, err := h.docs.GetConflicts(ctx, p.DocumentID)
	if err != nil {
		slog.Error("failed to load conflicts", "doc", p.DocumentID, "err", err)
		conflicts = []types.ConflictMarker{}
	}
	if conflicts == nil {
		conflicts = []types.ConflictMarker{}
	}

	blocksJSON, _ := json.Marshal(blocks)
	conflictsJSON, _ := json.Marshal(conflicts)

	resp, _ := MarshalMessage(TypeDocumentState, DocumentStatePayload{
		DocumentID: p.DocumentID,
		Title:      doc.Title,
		Version:    doc.Version,
		Blocks:     blocksJSON,
		Conflicts:  conflictsJSON,
	})
	client.send <- resp

	h.initPresence(client, roomID)
}

func (h *Hub) handleDocLeave(client *Client, raw json.RawMessage) {
	var p DocumentLeavePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return
	}
	roomID := "doc:" + p.DocumentID
	h.clearPresence(client, roomID)
	h.removeFromRoom(client, roomID)
}

func (h *Hub) handleDocOp(client *Client, raw json.RawMessage) {
	var p DocumentOpPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		h.sendError(client, "invalid document operation payload")
		return
	}

	roomID := "doc:" + p.DocumentID
	if !client.rooms[roomID] {
		h.sendError(client, "join document first")
		return
	}

	var op ot.Operation
	if err := json.Unmarshal(p.Op, &op); err != nil {
		h.sendError(client, "invalid operation format")
		return
	}
	op.UserID = client.userID

	result, err := h.otEngine.ApplyOperation(p.DocumentID, op)
	if err != nil {
		slog.Error("OT apply failed", "doc", p.DocumentID, "err", err)
		h.sendError(client, "operation failed")
		return
	}

	ctx := context.Background()
	if err := h.docs.ApplyBlockOp(ctx, p.DocumentID, result.TransformedOp); err != nil {
		slog.Error("block apply failed", "doc", p.DocumentID, "err", err)
	}

	ackData, _ := MarshalMessage(TypeDocumentAck, DocumentAckPayload{
		DocumentID:    p.DocumentID,
		OpID:          result.TransformedOp.ID,
		ServerVersion: result.NewVersion,
	})
	client.send <- ackData

	broadcastOp, _ := json.Marshal(result.TransformedOp)
	broadcastData, _ := MarshalMessage(TypeDocumentOperation, DocumentOpPayload{
		DocumentID: p.DocumentID,
		Op:         broadcastOp,
	})
	h.broadcastToRoom(roomID, broadcastData, client)

	for _, conflict := range result.Conflicts {
		cm, err := h.docs.CreateConflictMarker(ctx, p.DocumentID, conflict.BlockID,
			conflict.OpA.Content.Text, conflict.OpB.Content.Text,
			conflict.OpA.UserID, conflict.OpB.UserID)
		if err != nil {
			slog.Error("create conflict marker failed", "err", err)
			continue
		}

		cmJSON, _ := json.Marshal(cm)
		conflictData, _ := MarshalMessage(TypeDocumentConflict, DocumentConflictPayload{
			DocumentID: p.DocumentID,
			Conflict:   cmJSON,
		})
		h.broadcastToRoom(roomID, conflictData, nil)
	}
}

// --- Presence ---

func (h *Hub) handlePresenceUpdate(client *Client, raw json.RawMessage) {
	if h.redis == nil {
		return
	}

	var p PresenceUpdatePayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return
	}

	if !client.rooms[p.RoomID] {
		return
	}

	ctx := context.Background()

	incoming := types.PresenceData{
		UserID:    client.userID,
		Username:  client.username,
		Cursor:    p.Cursor,
		Selection: p.Selection,
		Typing:    p.Typing,
	}

	// Merge with existing presence via CRDT
	existing, _ := h.redis.GetPresence(ctx, p.RoomID)
	for _, e := range existing {
		if e.UserID == client.userID {
			incoming = mergePresenceData(e, incoming)
			break
		}
	}

	if err := h.redis.SetPresence(ctx, p.RoomID, incoming); err != nil {
		slog.Error("set presence failed", "room", p.RoomID, "err", err)
		return
	}

	h.broadcastPresenceState(p.RoomID)
}

func (h *Hub) initPresence(client *Client, roomID string) {
	if h.redis == nil {
		return
	}
	ctx := context.Background()
	entry := types.PresenceData{
		UserID:   client.userID,
		Username: client.username,
	}
	if err := h.redis.SetPresence(ctx, roomID, entry); err != nil {
		slog.Error("init presence failed", "room", roomID, "err", err)
	}
	h.broadcastPresenceState(roomID)
}

func (h *Hub) clearPresence(client *Client, roomID string) {
	if h.redis == nil {
		return
	}
	ctx := context.Background()
	h.redis.RemovePresence(ctx, roomID, client.userID)

	data, _ := MarshalMessage(TypePresenceLeave, PresenceLeavePayload{
		RoomID: roomID,
		UserID: client.userID,
	})
	h.broadcastToRoom(roomID, data, client)
}

func (h *Hub) broadcastPresenceState(roomID string) {
	if h.redis == nil {
		return
	}
	ctx := context.Background()
	members, err := h.redis.GetPresence(ctx, roomID)
	if err != nil {
		slog.Error("get presence failed", "room", roomID, "err", err)
		return
	}

	data, _ := MarshalMessage(TypePresenceState, PresenceStatePayload{
		RoomID:  roomID,
		Members: members,
	})
	h.broadcastToRoom(roomID, data, nil)
}

func mergePresenceData(existing, incoming types.PresenceData) types.PresenceData {
	a := toCRDT(existing)
	b := toCRDT(incoming)
	b.UpdatedAt = time.Now()

	merged := crdt.MergePresence(a, b)

	result := types.PresenceData{
		UserID:   merged.UserID,
		Username: incoming.Username,
		Cursor: types.CursorPosition{
			BlockID: merged.Cursor.BlockID,
			Offset:  merged.Cursor.Offset,
		},
		Typing: merged.Typing,
	}
	if merged.Selection != nil {
		result.Selection = &types.SelectionSpan{
			Start: types.CursorPosition{
				BlockID: merged.Selection.Start.BlockID,
				Offset:  merged.Selection.Start.Offset,
			},
			End: types.CursorPosition{
				BlockID: merged.Selection.End.BlockID,
				Offset:  merged.Selection.End.Offset,
			},
		}
	}
	return result
}

func toCRDT(d types.PresenceData) crdt.PresenceState {
	s := crdt.PresenceState{
		UserID: d.UserID,
		Cursor: crdt.CursorPos{BlockID: d.Cursor.BlockID, Offset: d.Cursor.Offset},
		Typing: d.Typing,
		Clock:  crdt.NewVectorClock(),
		Status: make(map[string]bool),
	}
	if d.UpdatedAt > 0 {
		s.UpdatedAt = time.Unix(d.UpdatedAt, 0)
	}
	if d.Selection != nil {
		s.Selection = &crdt.SelectionRange{
			Start: crdt.CursorPos{BlockID: d.Selection.Start.BlockID, Offset: d.Selection.Start.Offset},
			End:   crdt.CursorPos{BlockID: d.Selection.End.BlockID, Offset: d.Selection.End.Offset},
		}
	}
	return s
}
