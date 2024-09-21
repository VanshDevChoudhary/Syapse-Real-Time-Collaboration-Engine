import { writable, get } from 'svelte/store';
import { ws } from './websocket';

export interface ChatMessage {
	channel_id: string;
	message_id: string;
	user_id: string;
	username: string;
	content: string;
	created_at: string;
}

interface HistoryPayload {
	channel_id: string;
	messages: ChatMessage[];
	has_more: boolean;
}

function createMessageStore() {
	const messages = writable<ChatMessage[]>([]);
	const hasMore = writable(false);
	const loading = writable(false);
	let currentChannel: string | null = null;
	let unsubHistory: (() => void) | null = null;
	let unsubMessage: (() => void) | null = null;

	function joinChannel(channelId: string) {
		if (currentChannel === channelId) return;

		leaveChannel();
		currentChannel = channelId;
		messages.set([]);
		hasMore.set(false);

		unsubHistory = ws.on('channel:history', (payload: HistoryPayload) => {
			if (payload.channel_id !== currentChannel) return;
			// history comes newest-first, reverse for display
			const reversed = [...payload.messages].reverse();
			messages.set(reversed);
			hasMore.set(payload.has_more);
			loading.set(false);
		});

		unsubMessage = ws.on('channel:message', (payload: ChatMessage) => {
			if (payload.channel_id !== currentChannel) return;
			messages.update(msgs => [...msgs, payload]);
		});

		loading.set(true);
		ws.send('channel:join', { channel_id: channelId });
	}

	function leaveChannel() {
		if (currentChannel) {
			ws.send('channel:leave', { channel_id: currentChannel });
		}
		unsubHistory?.();
		unsubMessage?.();
		unsubHistory = null;
		unsubMessage = null;
		currentChannel = null;
		messages.set([]);
	}

	function sendMessage(content: string) {
		if (!currentChannel || !content.trim()) return;
		ws.send('channel:message', {
			channel_id: currentChannel,
			content: content.trim(),
		});
	}

	function sendTyping(typing: boolean) {
		if (!currentChannel) return;
		ws.send('channel:typing', {
			channel_id: currentChannel,
			typing,
		});
	}

	function loadMore() {
		if (!currentChannel) return;
		const current = get(messages);
		if (current.length === 0) return;
		// oldest message is first in the array
		const oldest = current[0];
		loading.set(true);
		// TODO: implement load-more via WS or REST pagination
	}

	return {
		messages,
		hasMore,
		loading,
		joinChannel,
		leaveChannel,
		sendMessage,
		sendTyping,
		loadMore,
	};
}

export const messageStore = createMessageStore();
