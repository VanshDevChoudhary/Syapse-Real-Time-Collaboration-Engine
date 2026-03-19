package ws

import (
	"encoding/json"

	"github.com/VanshDevChoudhary/synapse/pkg/types"
)

const (
	TypeChannelJoin    = "channel:join"
	TypeChannelLeave   = "channel:leave"
	TypeChannelMessage = "channel:message"
	TypeChannelTyping  = "channel:typing"
	TypeChannelHistory = "channel:history"
	TypeError          = "error"

	TypeDocumentJoin      = "document:join"
	TypeDocumentLeave     = "document:leave"
	TypeDocumentOperation = "document:operation"
	TypeDocumentState     = "document:state"
	TypeDocumentAck       = "document:ack"
	TypeDocumentConflict  = "document:conflict"

	TypePresenceUpdate = "presence:update"
	TypePresenceState  = "presence:state"
	TypePresenceLeave  = "presence:leave"

	TypeWebRTCOffer  = "webrtc:offer"
	TypeWebRTCAnswer = "webrtc:answer"
	TypeWebRTCICE    = "webrtc:ice"

	TypeSystemNegotiateP2P = "system:negotiate-p2p"
)

// Message is the wire format for all WebSocket communication.
type Message struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type JoinPayload struct {
	ChannelID string `json:"channel_id"`
}

type LeavePayload struct {
	ChannelID string `json:"channel_id"`
}

type ChatPayload struct {
	ChannelID string `json:"channel_id"`
	Content   string `json:"content"`
}

type TypingPayload struct {
	ChannelID string `json:"channel_id"`
	Username  string `json:"username"`
	Typing    bool   `json:"typing"`
}

type MessageBroadcast struct {
	ChannelID string `json:"channel_id"`
	MessageID string `json:"message_id"`
	UserID    string `json:"user_id"`
	Username  string `json:"username"`
	Content   string `json:"content"`
	CreatedAt string `json:"created_at"`
}

type HistoryResponse struct {
	ChannelID string             `json:"channel_id"`
	Messages  []MessageBroadcast `json:"messages"`
	HasMore   bool               `json:"has_more"`
}

type ErrorPayload struct {
	Message string `json:"message"`
}

type DocumentJoinPayload struct {
	DocumentID string `json:"document_id"`
}

type DocumentLeavePayload struct {
	DocumentID string `json:"document_id"`
}

type DocumentOpPayload struct {
	DocumentID string          `json:"document_id"`
	Op         json.RawMessage `json:"op"`
}

type DocumentStatePayload struct {
	DocumentID string          `json:"document_id"`
	Title      string          `json:"title"`
	Version    int             `json:"version"`
	Blocks     json.RawMessage `json:"blocks"`
	Conflicts  json.RawMessage `json:"conflicts"`
}

type DocumentAckPayload struct {
	DocumentID    string `json:"document_id"`
	OpID          string `json:"op_id"`
	ServerVersion int    `json:"server_version"`
}

type DocumentConflictPayload struct {
	DocumentID string          `json:"document_id"`
	Conflict   json.RawMessage `json:"conflict"`
}

// MarshalMessage encodes a typed message for sending over the wire.
func MarshalMessage(msgType string, payload interface{}) ([]byte, error) {
	p, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return json.Marshal(Message{Type: msgType, Payload: p})
}

// UnmarshalMessage decodes an incoming wire message.
func UnmarshalMessage(data []byte) (*Message, error) {
	var msg Message
	if err := json.Unmarshal(data, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

// PresenceUpdatePayload is sent by clients to report cursor/typing state.
type PresenceUpdatePayload struct {
	RoomID    string              `json:"room_id"`
	Cursor    types.CursorPosition `json:"cursor"`
	Selection *types.SelectionSpan `json:"selection,omitempty"`
	Typing    bool                 `json:"typing"`
}

// PresenceStatePayload broadcasts the full member list for a room.
type PresenceStatePayload struct {
	RoomID  string             `json:"room_id"`
	Members []types.PresenceData `json:"members"`
}

// PresenceLeavePayload notifies that a user left a room.
type PresenceLeavePayload struct {
	RoomID string `json:"room_id"`
	UserID string `json:"user_id"`
}

// WebRTCSignalPayload carries SDP offers/answers between peers.
type WebRTCSignalPayload struct {
	RoomID   string          `json:"room_id"`
	TargetID string          `json:"target_id"`
	FromID   string          `json:"from_id"`
	SDP      json.RawMessage `json:"sdp"`
}

// WebRTCICEPayload carries ICE candidates between peers.
type WebRTCICEPayload struct {
	RoomID    string          `json:"room_id"`
	TargetID  string          `json:"target_id"`
	FromID    string          `json:"from_id"`
	Candidate json.RawMessage `json:"candidate"`
}

// NegotiateP2PPayload tells clients in a room to start P2P negotiation.
type NegotiateP2PPayload struct {
	RoomID  string   `json:"room_id"`
	PeerIDs []string `json:"peer_ids"`
}
