import { writable, get } from 'svelte/store';
import { ws } from './websocket';
import { auth } from './auth';
import { p2p } from '../webrtc/manager';

export interface CursorPos {
	block_id: string;
	offset: number;
}

export interface SelectionRange {
	start: CursorPos;
	end: CursorPos;
}

export interface PresenceMember {
	user_id: string;
	username: string;
	cursor: CursorPos;
	selection?: SelectionRange;
	typing: boolean;
}

const COLORS = [
	'#f87171', '#fb923c', '#facc15', '#4ade80',
	'#22d3ee', '#818cf8', '#c084fc', '#f472b6',
];

export function getUserColor(userId: string): string {
	let hash = 0;
	for (let i = 0; i < userId.length; i++) {
		hash = ((hash << 5) - hash) + userId.charCodeAt(i);
		hash |= 0;
	}
	return COLORS[Math.abs(hash) % COLORS.length];
}

interface PresenceState {
	room_id: string;
	members: PresenceMember[];
}

interface PresenceLeave {
	room_id: string;
	user_id: string;
}

function createPresenceStore() {
	const members = writable<Map<string, PresenceMember>>(new Map());
	let currentRoom: string | null = null;
	let unsubState: (() => void) | null = null;
	let unsubLeave: (() => void) | null = null;
	let cursorDebounce: ReturnType<typeof setTimeout> | null = null;
	let selDebounce: ReturnType<typeof setTimeout> | null = null;
	let heartbeatInterval: ReturnType<typeof setInterval> | null = null;

	function join(roomID: string) {
		if (currentRoom === roomID) return;
		leave();
		currentRoom = roomID;
		members.set(new Map());

		unsubState = ws.on('presence:state', (payload: PresenceState) => {
			if (payload.room_id !== currentRoom) return;
			const myId = get(auth).user?.id;
			const map = new Map<string, PresenceMember>();
			for (const m of payload.members) {
				if (m.user_id !== myId) {
					map.set(m.user_id, m);
				}
			}
			members.set(map);
		});

		unsubLeave = ws.on('presence:leave', (payload: PresenceLeave) => {
			if (payload.room_id !== currentRoom) return;
			members.update(m => {
				m.delete(payload.user_id);
				return new Map(m);
			});
		});

		heartbeatInterval = setInterval(() => {
			if (!currentRoom) return;
			ws.send('presence:update', {
				room_id: currentRoom,
				cursor: { block_id: '', offset: 0 },
				typing: false,
			});
		}, 30_000);
	}

	function leave() {
		unsubState?.();
		unsubLeave?.();
		unsubState = null;
		unsubLeave = null;
		currentRoom = null;
		members.set(new Map());
		if (cursorDebounce) clearTimeout(cursorDebounce);
		if (selDebounce) clearTimeout(selDebounce);
		if (heartbeatInterval) {
			clearInterval(heartbeatInterval);
			heartbeatInterval = null;
		}
	}

	function sendPresenceUpdate(payload: Record<string, unknown>) {
		if (!p2p.sendPresence(payload)) {
			ws.send('presence:update', payload);
		}
	}

	function sendCursor(cursor: CursorPos) {
		if (!currentRoom) return;
		if (cursorDebounce) clearTimeout(cursorDebounce);
		cursorDebounce = setTimeout(() => {
			sendPresenceUpdate({
				room_id: currentRoom,
				cursor,
				typing: false,
			});
		}, 50);
	}

	function sendSelection(selection: SelectionRange) {
		if (!currentRoom) return;
		if (selDebounce) clearTimeout(selDebounce);
		selDebounce = setTimeout(() => {
			sendPresenceUpdate({
				room_id: currentRoom,
				cursor: selection.start,
				selection,
				typing: false,
			});
		}, 50);
	}

	function sendTyping(typing: boolean) {
		if (!currentRoom) return;
		sendPresenceUpdate({
			room_id: currentRoom,
			cursor: { block_id: '', offset: 0 },
			typing,
		});
	}

	return {
		members,
		join,
		leave,
		sendCursor,
		sendSelection,
		sendTyping,
	};
}

export const presenceStore = createPresenceStore();
