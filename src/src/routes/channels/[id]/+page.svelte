<script lang="ts">
	import { page } from '$app/stores';
	import { onDestroy } from 'svelte';
	import { channels } from '$lib/stores/channels';
	import { messageStore } from '$lib/stores/messages';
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
	let searchQuery = '';
	let showMemberPanel = false;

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
		presenceStore.join(channelId);
		messageStore.joinChannel(channelId);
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
		typingUsers.length === 1 ? `${typingUsers[0]} is composing...` :
		`${typingUsers.slice(0, 2).join(', ')} are composing...`;

	const docIcons = [
		'M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z',
		'M7 21h10a2 2 0 002-2V9.414a1 1 0 00-.293-.707l-5.414-5.414A1 1 0 0012.586 3H7a2 2 0 00-2 2v14a2 2 0 002 2z',
	];
</script>

<div class="flex-1 flex flex-col min-h-0 bg-espresso-900">
	<!-- Channel Header -->
	<header class="h-14 flex items-center justify-between px-6 border-b border-espresso-400/20 bg-espresso-900 shrink-0">
		<div class="flex items-center gap-3">
			<svg class="w-5 h-5 text-espresso-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
				<path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M7 20l4-16m2 16l4-16M6 9h14M4 15h14"/>
			</svg>
			<h2 class="text-lg font-bold tracking-tight text-espresso-200 uppercase">
				{currentChannel?.name ?? 'Loading...'}
			</h2>
		</div>

		<div class="flex items-center gap-4">
			<!-- Search -->
			<div class="hidden md:flex items-center bg-espresso-800 border border-espresso-700 px-3 py-1.5 {searchQuery ? 'border-amber/50' : ''}">
				<svg class="w-4 h-4 text-espresso-500 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z"/></svg>
				<input bind:value={searchQuery} class="bg-transparent border-none focus:ring-0 text-sm text-espresso-300 w-40 placeholder:text-espresso-600 p-0" placeholder="Search messages..." type="text"/>
				{#if searchQuery}
					<button on:click={() => searchQuery = ''} class="ml-1 text-espresso-500 hover:text-espresso-300">
						<svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/></svg>
					</button>
				{/if}
			</div>

			<!-- Members toggle -->
			<button on:click={() => showMemberPanel = !showMemberPanel} class="transition-colors {showMemberPanel ? 'text-amber' : 'text-espresso-500 hover:text-amber'}" title="Toggle members">
				<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 20h5v-2a3 3 0 00-5.356-1.857M17 20H7m10 0v-2c0-.656-.126-1.283-.356-1.857M7 20H2v-2a3 3 0 015.356-1.857M7 20v-2c0-.656.126-1.283.356-1.857m0 0a5.002 5.002 0 019.288 0M15 7a3 3 0 11-6 0 3 3 0 016 0z"/></svg>
			</button>
		</div>
	</header>

	<!-- Resources bar (documents) -->
	{#if docs.length > 0 || showDocCreate}
		<div class="flex items-center gap-3 px-6 py-2.5 border-b border-espresso-700/50 bg-espresso-800/50 overflow-x-auto shrink-0">
			<span class="text-[10px] uppercase font-bold text-espresso-500 tracking-widest mr-1 shrink-0">Resources:</span>
			{#each docs as doc (doc.id)}
				<a
					href="/documents/{doc.id}"
					class="flex h-7 shrink-0 items-center gap-2 border border-espresso-700 bg-espresso-800 px-3 hover:border-amber/50 cursor-pointer transition-colors"
				>
					<svg class="w-4 h-4 text-amber" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d={docIcons[0]}/></svg>
					<span class="text-espresso-200 text-xs font-medium">{doc.title}</span>
				</a>
			{/each}
			<button
				on:click={() => showDocCreate = !showDocCreate}
				class="flex h-7 shrink-0 items-center gap-1.5 border border-dashed border-espresso-700 px-3 text-espresso-500 hover:border-amber hover:text-amber transition-colors"
			>
				<svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4"/></svg>
				<span class="text-xs font-medium">Add Doc</span>
			</button>
		</div>
	{/if}

	{#if showDocCreate}
		<form on:submit|preventDefault={createDoc} class="px-6 py-2.5 border-b border-espresso-700/50 flex gap-3 bg-espresso-800/30 shrink-0">
			<input
				type="text"
				bind:value={newDocTitle}
				placeholder="Document title..."
				class="flex-1 bg-espresso-900 text-sm text-espresso-200 px-3 py-1.5 border border-espresso-700 focus:outline-none focus:ring-1 focus:ring-amber focus:border-amber"
				disabled={creatingDoc}
			/>
			<button
				type="submit"
				disabled={creatingDoc || !newDocTitle.trim()}
				class="px-4 py-1.5 text-xs font-bold uppercase tracking-widest bg-amber text-espresso-900 hover:bg-amber-hover disabled:opacity-40 transition-colors"
			>Create</button>
		</form>
	{/if}

	<div class="flex flex-1 min-h-0">
		<div class="flex-1 flex flex-col min-h-0">
			<!-- Message Feed -->
			<MessageFeed {searchQuery} />

			<!-- Typing Indicator -->
			{#if typingUsers.length > 0}
				<div class="px-6 py-1.5 shrink-0">
					<p class="text-[11px] italic text-espresso-400 font-medium">{typingText}</p>
				</div>
			{/if}

			<!-- Message Input -->
			<MessageInput channelName={currentChannel?.name ?? ''} />
		</div>

		<!-- Member Side Panel -->
		{#if showMemberPanel}
			<aside class="w-56 border-l border-espresso-700/50 bg-espresso-800/50 shrink-0 overflow-y-auto py-4">
				<div class="px-4 mb-3">
					<span class="text-[10px] font-bold uppercase tracking-widest text-espresso-500">Online</span>
				</div>
				{#each typingUsers as user}
					<div class="px-4 py-1 text-xs text-amber italic">{user} typing...</div>
				{/each}
				<div class="px-4 text-xs text-espresso-500 mt-2">Member list synced via sidebar</div>
			</aside>
		{/if}
	</div>
</div>
