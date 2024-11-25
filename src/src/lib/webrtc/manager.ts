import { writable, get } from 'svelte/store';
import { ws } from '../stores/websocket';
import { auth } from '../stores/auth';

export type Transport = 'server' | 'p2p';

const STUN_CONFIG: RTCConfiguration = {
	iceServers: [{ urls: 'stun:stun.l.google.com:19302' }],
};

const CHANNEL_LABEL = 'presence';

interface PeerEntry {
	pc: RTCPeerConnection;
	dc: RTCDataChannel | null;
	ready: boolean;
}

function createP2PManager() {
	const transport = writable<Transport>('server');
	const peers = new Map<string, PeerEntry>();
	let currentRoom: string | null = null;
	let onPresenceMessage: ((data: string) => void) | null = null;
	let unsubOffer: (() => void) | null = null;
	let unsubAnswer: (() => void) | null = null;
	let unsubICE: (() => void) | null = null;
	let unsubNegotiate: (() => void) | null = null;

	function init() {
		unsubNegotiate = ws.on('system:negotiate-p2p', handleNegotiate);
		unsubOffer = ws.on('webrtc:offer', handleOffer);
		unsubAnswer = ws.on('webrtc:answer', handleAnswer);
		unsubICE = ws.on('webrtc:ice', handleICE);
	}

	function destroy() {
		unsubNegotiate?.();
		unsubOffer?.();
		unsubAnswer?.();
		unsubICE?.();
		closeAll();
	}

	function setRoom(roomID: string | null) {
		if (currentRoom && currentRoom !== roomID) {
			closeAll();
		}
		currentRoom = roomID;
	}

	function setPresenceHandler(fn: (data: string) => void) {
		onPresenceMessage = fn;
	}

	function handleNegotiate(payload: { room_id: string; peer_ids: string[] }) {
		if (payload.room_id !== currentRoom) return;
		if (typeof RTCPeerConnection === 'undefined') return;

		const myId = get(auth).user?.id;
		if (!myId) return;

		for (const peerID of payload.peer_ids) {
			if (peerID === myId) continue;
			if (peers.has(peerID)) continue;
			createOffer(peerID);
		}
	}

	function createOffer(targetID: string) {
		const pc = new RTCPeerConnection(STUN_CONFIG);
		const dc = pc.createDataChannel(CHANNEL_LABEL);
		const entry: PeerEntry = { pc, dc, ready: false };
		peers.set(targetID, entry);

		setupDataChannel(dc, targetID);
		setupICE(pc, targetID);

		pc.createOffer()
			.then(offer => pc.setLocalDescription(offer))
			.then(() => {
				ws.send('webrtc:offer', {
					room_id: currentRoom,
					target_id: targetID,
					sdp: pc.localDescription,
				});
			})
			.catch(() => cleanupPeer(targetID));
	}

	function handleOffer(payload: { room_id: string; from_id: string; sdp: RTCSessionDescriptionInit }) {
		if (payload.room_id !== currentRoom) return;
		if (typeof RTCPeerConnection === 'undefined') return;

		const pc = new RTCPeerConnection(STUN_CONFIG);
		const entry: PeerEntry = { pc, dc: null, ready: false };
		peers.set(payload.from_id, entry);

		setupICE(pc, payload.from_id);

		pc.ondatachannel = (ev) => {
			if (ev.channel.label === CHANNEL_LABEL) {
				entry.dc = ev.channel;
				setupDataChannel(ev.channel, payload.from_id);
			}
		};

		pc.setRemoteDescription(payload.sdp)
			.then(() => pc.createAnswer())
			.then(answer => pc.setLocalDescription(answer))
			.then(() => {
				ws.send('webrtc:answer', {
					room_id: currentRoom,
					target_id: payload.from_id,
					sdp: pc.localDescription,
				});
			})
			.catch(() => cleanupPeer(payload.from_id));
	}

	function handleAnswer(payload: { room_id: string; from_id: string; sdp: RTCSessionDescriptionInit }) {
		if (payload.room_id !== currentRoom) return;
		const entry = peers.get(payload.from_id);
		if (!entry) return;
		entry.pc.setRemoteDescription(payload.sdp).catch(() => cleanupPeer(payload.from_id));
	}

	function handleICE(payload: { room_id: string; from_id: string; candidate: RTCIceCandidateInit }) {
		if (payload.room_id !== currentRoom) return;
		const entry = peers.get(payload.from_id);
		if (!entry) return;
		entry.pc.addIceCandidate(new RTCIceCandidate(payload.candidate)).catch(() => {});
	}

	function setupICE(pc: RTCPeerConnection, targetID: string) {
		pc.onicecandidate = (ev) => {
			if (ev.candidate) {
				ws.send('webrtc:ice', {
					room_id: currentRoom,
					target_id: targetID,
					candidate: ev.candidate.toJSON(),
				});
			}
		};

		pc.onconnectionstatechange = () => {
			if (pc.connectionState === 'failed' || pc.connectionState === 'disconnected' || pc.connectionState === 'closed') {
				cleanupPeer(targetID);
			}
		};
	}

	function setupDataChannel(dc: RTCDataChannel, peerID: string) {
		dc.onopen = () => {
			const entry = peers.get(peerID);
			if (entry) entry.ready = true;
			updateTransport();
		};

		dc.onclose = () => {
			cleanupPeer(peerID);
		};

		dc.onerror = () => {
			cleanupPeer(peerID);
		};

		dc.onmessage = (ev) => {
			// only accept presence messages via P2P
			try {
				const msg = JSON.parse(ev.data);
				if (msg.type === 'presence:update' || msg.type === 'presence:state') {
					onPresenceMessage?.(ev.data);
				}
			} catch {
				// not json, drop it
			}
		};
	}

	function cleanupPeer(peerID: string) {
		const entry = peers.get(peerID);
		if (entry) {
			entry.dc?.close();
			entry.pc.close();
			peers.delete(peerID);
		}
		updateTransport();
	}

	function closeAll() {
		for (const [id] of peers) {
			cleanupPeer(id);
		}
		transport.set('server');
	}

	function updateTransport() {
		let anyReady = false;
		for (const entry of peers.values()) {
			if (entry.ready) {
				anyReady = true;
				break;
			}
		}
		transport.set(anyReady ? 'p2p' : 'server');
	}

	// Send presence update — returns true if sent via P2P, false if caller should use WS
	function sendPresence(payload: unknown): boolean {
		if (get(transport) !== 'p2p') return false;

		const msg = JSON.stringify({ type: 'presence:update', payload });
		let sent = false;
		for (const entry of peers.values()) {
			if (entry.ready && entry.dc && entry.dc.readyState === 'open') {
				entry.dc.send(msg);
				sent = true;
			}
		}
		return sent;
	}

	return {
		transport,
		init,
		destroy,
		setRoom,
		setPresenceHandler,
		sendPresence,
	};
}

export const p2p = createP2PManager();
