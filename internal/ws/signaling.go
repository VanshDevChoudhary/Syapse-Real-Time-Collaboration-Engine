package ws

import (
	"encoding/json"
	"log/slog"
)

// handleWebRTCOffer relays an SDP offer from one peer to another.
func (h *Hub) handleWebRTCOffer(client *Client, raw json.RawMessage) {
	h.relaySignal(client, raw, TypeWebRTCOffer)
}

// handleWebRTCAnswer relays an SDP answer back to the offering peer.
func (h *Hub) handleWebRTCAnswer(client *Client, raw json.RawMessage) {
	h.relaySignal(client, raw, TypeWebRTCAnswer)
}

func (h *Hub) relaySignal(client *Client, raw json.RawMessage, msgType string) {
	var p WebRTCSignalPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		h.sendError(client, "invalid webrtc signal")
		return
	}

	if !client.rooms[p.RoomID] {
		return
	}

	p.FromID = client.userID

	target := h.findClientInRoom(p.RoomID, p.TargetID)
	if target == nil {
		return
	}

	data, _ := MarshalMessage(msgType, p)
	select {
	case target.send <- data:
	default:
		slog.Warn("dropping webrtc signal for slow peer", "target", p.TargetID)
	}
}

// handleWebRTCICE relays an ICE candidate to the target peer.
func (h *Hub) handleWebRTCICE(client *Client, raw json.RawMessage) {
	var p WebRTCICEPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		h.sendError(client, "invalid ice candidate")
		return
	}

	if !client.rooms[p.RoomID] {
		return
	}

	p.FromID = client.userID

	target := h.findClientInRoom(p.RoomID, p.TargetID)
	if target == nil {
		return
	}

	data, _ := MarshalMessage(TypeWebRTCICE, p)
	select {
	case target.send <- data:
	default:
		slog.Warn("dropping ice candidate for slow peer", "target", p.TargetID)
	}
}

func (h *Hub) findClientInRoom(roomID, userID string) *Client {
	room, ok := h.rooms[roomID]
	if !ok {
		return nil
	}
	for c := range room {
		if c.userID == userID {
			return c
		}
	}
	return nil
}

// sendNegotiateP2P notifies all clients in a room to begin P2P negotiation.
func (h *Hub) sendNegotiateP2P(roomID string) {
	room, ok := h.rooms[roomID]
	if !ok {
		return
	}

	peerIDs := make([]string, 0, len(room))
	for c := range room {
		peerIDs = append(peerIDs, c.userID)
	}

	for c := range room {
		data, _ := MarshalMessage(TypeSystemNegotiateP2P, NegotiateP2PPayload{
			RoomID:  roomID,
			PeerIDs: peerIDs,
		})
		select {
		case c.send <- data:
		default:
		}
	}
}
