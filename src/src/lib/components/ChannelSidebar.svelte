<script lang="ts">
	import { channels } from '$lib/stores/channels';
	import { auth } from '$lib/stores/auth';
	import { presenceStore } from '$lib/stores/presence';
	import { goto } from '$app/navigation';
	import { page } from '$app/stores';
	import { api } from '$lib/api';

	interface Member { user_id: string; username: string; }

	let showCreate = false;
	let newName = '';
	let creating = false;
	let channelMembers: Member[] = [];

	const { members: presenceMembers } = presenceStore;

	$: activeId = $page.params.id ?? '';

	$: onlineIds = new Set(
		Array.from($presenceMembers.values()).map(m => m.user_id)
	);

	$: if (activeId) {
		loadMembers(activeId);
	}

	async function loadMembers(channelId: string) {
		try {
			channelMembers = await api<Member[]>(`/channels/${channelId}/members`);
		} catch {
			channelMembers = [];
		}
	}

	async function handleCreate() {
		if (!newName.trim()) return;
		creating = true;
		try {
			const ch = await channels.create(newName.trim());
			newName = '';
			showCreate = false;
			goto(`/channels/${ch.id}`);
		} catch (e) {
			// swallow for now
		} finally {
			creating = false;
		}
	}

	function logout() {
		auth.clear();
		goto('/login');
	}

	$: myId = $auth.user?.id;
</script>

<aside class="w-64 bg-gray-900 border-r border-gray-800 flex flex-col h-full">
	<div class="p-4 border-b border-gray-800">
		<h1 class="text-lg font-semibold text-white">Synapse</h1>
		<p class="text-xs text-gray-400 mt-1">{$auth.user?.username}</p>
	</div>

	<div class="flex-1 overflow-y-auto p-2">
		<div class="flex items-center justify-between px-2 py-1 mb-1">
			<span class="text-xs font-medium text-gray-500 uppercase tracking-wider">Channels</span>
			<button
				class="text-gray-500 hover:text-gray-300 text-lg leading-none"
				on:click={() => showCreate = !showCreate}
			>+</button>
		</div>

		{#if showCreate}
			<form on:submit|preventDefault={handleCreate} class="px-2 mb-2">
				<input
					type="text"
					bind:value={newName}
					placeholder="channel name"
					class="w-full bg-gray-800 text-sm text-gray-200 rounded px-2 py-1 focus:outline-none focus:ring-1 focus:ring-blue-500"
					disabled={creating}
				/>
			</form>
		{/if}

		{#each $channels as ch (ch.id)}
			<a
				href="/channels/{ch.id}"
				class="block px-3 py-1.5 rounded text-sm transition-colors
					{activeId === ch.id ? 'bg-gray-800 text-white' : 'text-gray-400 hover:text-gray-200 hover:bg-gray-800/50'}"
			>
				<span class="text-gray-500 mr-1">#</span>{ch.name}
			</a>
		{/each}

		{#if $channels.length === 0}
			<div class="px-3 py-4 text-center">
				<p class="text-xs text-gray-500 mb-2">No channels yet</p>
				<button
					on:click={() => showCreate = true}
					class="text-xs text-blue-400 hover:text-blue-300"
				>Create your first channel</button>
			</div>
		{/if}

		<!-- Members of active channel -->
		{#if activeId && channelMembers.length > 0}
			<div class="mt-4 px-2 py-1 mb-1">
				<span class="text-xs font-medium text-gray-500 uppercase tracking-wider">Members</span>
			</div>
			{#each channelMembers as member (member.user_id)}
				{@const online = onlineIds.has(member.user_id) || member.user_id === myId}
				<div class="flex items-center gap-2 px-3 py-1 text-sm">
					<span class="w-2 h-2 rounded-full flex-shrink-0 {online ? 'bg-green-400' : 'bg-gray-600'}"></span>
					<span class="{online ? 'text-gray-200' : 'text-gray-500'}">{member.username}</span>
				</div>
			{/each}
		{/if}
	</div>

	<div class="p-3 border-t border-gray-800">
		<button
			on:click={logout}
			class="text-xs text-gray-500 hover:text-gray-300 transition-colors"
		>Sign out</button>
	</div>
</aside>
