<script lang="ts">
	import { page } from '$app/stores';
	import { onDestroy } from 'svelte';
	import { channels } from '$lib/stores/channels';
	import { messageStore, type ChatMessage } from '$lib/stores/messages';
	import { ws } from '$lib/stores/websocket';
	import MessageFeed from '$lib/components/MessageFeed.svelte';
	import MessageInput from '$lib/components/MessageInput.svelte';

	let typingUsers: string[] = [];
	let typingTimers = new Map<string, ReturnType<typeof setTimeout>>();

	$: channelId = $page.params.id;
	$: currentChannel = $channels.find(c => c.id === channelId);

	$: if (channelId) {
		messageStore.joinChannel(channelId);
	}

	const unsubTyping = ws.on('channel:typing', (payload: { channel_id: string; username: string; typing: boolean }) => {
		if (payload.channel_id !== channelId) return;

		if (payload.typing) {
			if (!typingUsers.includes(payload.username)) {
				typingUsers = [...typingUsers, payload.username];
			}
			// clear after 3s of silence
			if (typingTimers.has(payload.username)) {
				clearTimeout(typingTimers.get(payload.username)!);
			}
			typingTimers.set(payload.username, setTimeout(() => {
				typingUsers = typingUsers.filter(u => u !== payload.username);
				typingTimers.delete(payload.username);
			}, 3000));
		} else {
			typingUsers = typingUsers.filter(u => u !== payload.username);
			if (typingTimers.has(payload.username)) {
				clearTimeout(typingTimers.get(payload.username)!);
				typingTimers.delete(payload.username);
			}
		}
	});

	onDestroy(() => {
		messageStore.leaveChannel();
		unsubTyping();
		typingTimers.forEach(t => clearTimeout(t));
	});

	$: typingText = typingUsers.length === 0 ? '' :
		typingUsers.length === 1 ? `${typingUsers[0]} is typing...` :
		`${typingUsers.slice(0, 2).join(', ')} are typing...`;
</script>

<div class="flex-1 flex flex-col min-h-0">
	<div class="border-b border-gray-800 px-4 py-3 flex items-center gap-2">
		<span class="text-gray-500">#</span>
		<h2 class="font-semibold text-gray-200">{currentChannel?.name ?? 'Loading...'}</h2>
	</div>

	<MessageFeed />

	{#if typingText}
		<div class="px-4 py-1 text-xs text-gray-500 italic">{typingText}</div>
	{/if}

	<MessageInput />
</div>
