import { writable, get } from 'svelte/store';
import { auth } from './auth';

type WSMessage = {
	type: string;
	payload: unknown;
};

// eslint-disable-next-line @typescript-eslint/no-explicit-any
type WSListener = (payload: any) => void;

const RECONNECT_BASE = 1000;
const RECONNECT_MAX = 30000;

function createWebSocketStore() {
	const connected = writable(false);
	let socket: WebSocket | null = null;
	const listeners = new Map<string, Set<WSListener>>();
	let reconnectTimer: ReturnType<typeof setTimeout> | null = null;
	let reconnectDelay = RECONNECT_BASE;
	let intentionalClose = false;
	let pendingQueue: string[] = [];

	function connect() {
		const state = get(auth);
		if (!state.accessToken) return;

		intentionalClose = false;

		const proto = location.protocol === 'https:' ? 'wss:' : 'ws:';
		const url = `${proto}//${location.host}/ws?token=${state.accessToken}`;

		socket = new WebSocket(url);

		socket.onopen = () => {
			connected.set(true);
			reconnectDelay = RECONNECT_BASE;
			for (const msg of pendingQueue) {
				socket!.send(msg);
			}
			pendingQueue = [];
		};

		socket.onclose = () => {
			connected.set(false);
			socket = null;
			if (!intentionalClose) {
				scheduleReconnect();
			}
		};

		socket.onerror = () => {
			socket?.close();
		};

		socket.onmessage = (ev) => {
			try {
				const msg: WSMessage = JSON.parse(ev.data);
				const handlers = listeners.get(msg.type);
				if (handlers) {
					handlers.forEach(fn => fn(msg.payload));
				}
			} catch {
				// ignore malformed messages
			}
		};
	}

	function scheduleReconnect() {
		if (reconnectTimer) return;
		reconnectTimer = setTimeout(() => {
			reconnectTimer = null;
			reconnectDelay = Math.min(reconnectDelay * 2, RECONNECT_MAX);
			connect();
		}, reconnectDelay);
	}

	function disconnect() {
		intentionalClose = true;
		pendingQueue = [];
		if (reconnectTimer) {
			clearTimeout(reconnectTimer);
			reconnectTimer = null;
		}
		socket?.close();
		socket = null;
		connected.set(false);
	}

	function send(type: string, payload: unknown) {
		const raw = JSON.stringify({ type, payload });
		if (socket && socket.readyState === WebSocket.OPEN) {
			socket.send(raw);
		} else {
			pendingQueue.push(raw);
		}
	}

	function on(type: string, fn: WSListener): () => void {
		if (!listeners.has(type)) {
			listeners.set(type, new Set());
		}
		listeners.get(type)!.add(fn);
		return () => {
			listeners.get(type)?.delete(fn);
		};
	}

	return {
		connected,
		connect,
		disconnect,
		send,
		on,
	};
}

export const ws = createWebSocketStore();
