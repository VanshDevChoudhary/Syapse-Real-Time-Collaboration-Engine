<script lang="ts">
	import { page } from '$app/stores';
	import { onDestroy } from 'svelte';
	import { channels } from '$lib/stores/channels';
	import { messageStore, type ChatMessage } from '$lib/stores/messages';
	import { presenceStore } from '$lib/stores/presence';
	import { ws } from '$lib/stores/websocket';
	import { api } from '$lib/api';
	import { goto } from '$app/navigation';
	import MessageFeed from '$lib/components/MessageFeed.svelte';
	import MessageInput from '$lib/components/MessageInput.svelte';

	interface DocEntry { id: string; title: string; channel_id: string; created_at: string; }

	let typingUsers: string[] = [];
	let typingTimers = new Map<string, ReturnType<typeof setTimeout>>();
	let docs: DocEntry[] = [];
	let showDocCreate = false;
	let newDocTitle = '';
	let creatingDoc = false;

	$: channelId = $page.params.id;
	$: currentChannel = $channels.find(c => c.id === channelId);

	$: if (channelId) {
		loadDocs(channelId);
	}

	async function loadDocs(chId: string) {
		try {
			docs = await api<DocEntry[]>(`/channels/${chId}/documents`);
		} catch { docs = []; }
	}

	async function createDoc() {
		if (!newDocTitle.trim() || creatingDoc) return;
		creatingDoc = true;
		try {
			const doc = await api<DocEntry>('/documents', {
				method: 'POST',
				body: JSON.stringify({ title: newDocTitle.trim(), channel_id: channelId }),
			});
			newDocTitle = '';
			showDocCreate = false;
			goto(`/documents/${doc.id}`);
		} catch {
			// swallow
		} finally {
			creatingDoc = false;
		}
	}

	$: if (channelId) {
		messageStore.joinChannel(channelId);
		presenceStore.join(channelId);
	}

	const unsubTyping = ws.on('channel:typing', (payload: { channel_id: string; username: string; typing: boolean }) => {
		if (payload.channel_id !== channelId) return;

		if (payload.typing) {
			if (!typingUsers.includes(payload.username)) {
				typingUsers = [...typingUsers, payload.username];
			}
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
		presenceStore.leave();
		unsubTyping();
		typingTimers.forEach(t => clearTimeout(t));
	});

	$: typingText = typingUsers.length === 0 ? '' :
		typingUsers.length === 1 ? `${typingUsers[0]} is typing...` :
		`${typingUsers.slice(0, 2).join(', ')} are typing...`;
</script>

<div class="flex-1 flex flex-col min-h-0">
	<div class="border-b border-gray-800 px-4 py-3 flex items-center justify-between">
		<div class="flex items-center gap-2">
			<span class="text-gray-500">#</span>
			<h2 class="font-semibold text-gray-200">{currentChannel?.name ?? 'Loading...'}</h2>
		</div>
		<div class="flex items-center gap-2">
			{#if docs.length > 0}
				<div class="flex gap-1">
					{#each docs as doc}
						<a href="/documents/{doc.id}" class="text-xs text-gray-400 hover:text-blue-400 px-2 py-1 rounded bg-gray-800/50 hover:bg-gray-800">{doc.title}</a>
					{/each}
				</div>
			{/if}
			<button
				on:click={() => showDocCreate = !showDocCreate}
				class="text-xs text-gray-500 hover:text-gray-300 px-2 py-1 rounded border border-gray-700 hover:border-gray-600"
			>+ Doc</button>
		</div>
	</div>

	{#if showDocCreate}
		<form on:submit|preventDefault={createDoc} class="px-4 py-2 border-b border-gray-800 flex gap-2">
			<input
				type="text"
				bind:value={newDocTitle}
				placeholder="Document title"
				class="flex-1 bg-gray-800 text-sm text-gray-200 rounded px-2 py-1 focus:outline-none focus:ring-1 focus:ring-blue-500"
				disabled={creatingDoc}
			/>
			<button
				type="submit"
				disabled={creatingDoc || !newDocTitle.trim()}
				class="px-3 py-1 text-sm bg-blue-600 text-white rounded hover:bg-blue-500 disabled:opacity-50"
			>Create</button>
		</form>
	{/if}

	<MessageFeed />

	{#if typingText}
		<div class="px-4 py-1 text-xs text-gray-500 italic">{typingText}</div>
	{/if}

	<MessageInput />
</div>
