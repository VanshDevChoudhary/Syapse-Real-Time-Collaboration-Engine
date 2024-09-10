package ws

import "encoding/json"

const (
	TypeChannelJoin    = "channel:join"
	TypeChannelLeave   = "channel:leave"
	TypeChannelMessage = "channel:message"
	TypeChannelTyping  = "channel:typing"
	TypeChannelHistory = "channel:history"
	TypeError          = "error"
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
