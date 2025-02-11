<script lang="ts">
	import { channels } from '$lib/stores/channels';
	import { auth } from '$lib/stores/auth';
	import { presenceStore } from '$lib/stores/presence';
	import { goto } from '$app/navigation';
	import { page } from '$app/stores';
	import { api } from '$lib/api';
	import SynapseLogo from './SynapseLogo.svelte';

	interface Member { user_id: string; username: string; }

	let showCreate = false;
	let newName = '';
	let creating = false;
	let channelMembers: Member[] = [];
	let showSettings = false;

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
		} catch {
			// swallow
		} finally {
			creating = false;
		}
	}

	function logout() {
		auth.clear();
		goto('/login');
	}

	function initial(name: string) {
		return name.charAt(0).toUpperCase();
	}

	$: myId = $auth.user?.id;
	$: isDocRoute = $page.url.pathname.startsWith('/documents');
</script>

<div class="flex h-full">
	<!-- Activity Rail -->
	<aside class="w-16 flex flex-col items-center py-4 gap-3 bg-espresso-800 border-r border-espresso-700/50">
		<a href="/" class="mb-2">
			<SynapseLogo size={28} showText={false} />
		</a>

		<div class="w-8 h-[1px] bg-espresso-700"></div>

		<!-- Nav icons -->
		<a
			href="/channels"
			class="w-10 h-10 rounded-lg flex items-center justify-center cursor-pointer transition-all
				{!isDocRoute ? 'bg-amber text-espresso-900' : 'bg-espresso-700 text-espresso-400 hover:text-espresso-200'}"
			title="Channels"
		>
			<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M7 20l4-16m2 16l4-16M6 9h14M4 15h14"/></svg>
		</a>

		<a
			href="/channels"
			class="w-10 h-10 rounded-lg flex items-center justify-center cursor-pointer transition-all
				{isDocRoute ? 'bg-amber text-espresso-900' : 'bg-espresso-700 text-espresso-400 hover:text-espresso-200'}"
			title="Documents"
		>
			<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"/></svg>
		</a>

		<!-- Spacer -->
		<div class="mt-auto flex flex-col items-center gap-3">
			<button
				on:click={() => showSettings = !showSettings}
				class="w-10 h-10 flex items-center justify-center transition-colors {showSettings ? 'text-amber' : 'text-espresso-500 hover:text-espresso-200'}"
				title="Settings"
			>
				<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M10.325 4.317c.426-1.756 2.924-1.756 3.35 0a1.724 1.724 0 002.573 1.066c1.543-.94 3.31.826 2.37 2.37a1.724 1.724 0 001.066 2.573c1.756.426 1.756 2.924 0 3.35a1.724 1.724 0 00-1.066 2.573c.94 1.543-.826 3.31-2.37 2.37a1.724 1.724 0 00-2.573 1.066c-.426 1.756-2.924 1.756-3.35 0a1.724 1.724 0 00-2.573-1.066c-1.543.94-3.31-.826-2.37-2.37a1.724 1.724 0 00-1.066-2.573c-1.756-.426-1.756-2.924 0-3.35a1.724 1.724 0 001.066-2.573c-.94-1.543.826-3.31 2.37-2.37.996.608 2.296.07 2.572-1.065z"/><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z"/></svg>
			</button>

			<!-- User avatar -->
			<div class="w-10 h-10 rounded-full bg-espresso-600 flex items-center justify-center text-sm font-bold text-espresso-200 border-2 border-green-600/70">
				{$auth.user ? initial($auth.user.username) : '?'}
			</div>
		</div>
	</aside>

	<!-- Channel List / Settings Panel -->
	<aside class="w-60 flex flex-col bg-espresso-800 border-r border-espresso-700/50">
		<header class="h-14 flex items-center justify-between px-4 border-b border-espresso-700/50">
			<h1 class="font-bold text-sm tracking-tight text-espresso-100">{showSettings ? 'Settings' : 'Workspace'}</h1>
			{#if showSettings}
				<button on:click={() => showSettings = false} class="text-espresso-500 hover:text-espresso-200 transition-colors">
					<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12"/></svg>
				</button>
			{:else}
				<svg class="w-4 h-4 text-espresso-500" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 9l-7 7-7-7"/></svg>
			{/if}
		</header>

		{#if showSettings}
			<div class="flex-1 overflow-y-auto py-6 px-4 flex flex-col gap-6">
				<!-- Profile -->
				<section class="flex flex-col items-center gap-3">
					<div class="w-16 h-16 rounded-full bg-espresso-600 flex items-center justify-center text-xl font-bold text-espresso-200 border-2 border-green-600/70">
						{$auth.user ? initial($auth.user.username) : '?'}
					</div>
					<div class="text-center">
						<p class="text-sm font-bold text-espresso-100">{$auth.user?.username ?? 'Unknown'}</p>
						<p class="text-xs text-espresso-500">{$auth.user?.email ?? ''}</p>
					</div>
					<span class="text-[9px] uppercase tracking-widest px-2 py-0.5 bg-green-500/20 text-green-400 font-bold">Online</span>
				</section>

				<div class="h-px bg-espresso-700"></div>

				<!-- Preferences -->
				<section class="space-y-3">
					<span class="text-[10px] font-bold uppercase tracking-widest text-espresso-500">Preferences</span>
					<div class="space-y-2">
						<div class="flex items-center justify-between text-sm">
							<span class="text-espresso-400">Theme</span>
							<span class="text-espresso-200 text-xs font-medium">Midnight Espresso</span>
						</div>
						<div class="flex items-center justify-between text-sm">
							<span class="text-espresso-400">Notifications</span>
							<span class="text-espresso-200 text-xs font-medium">All</span>
						</div>
					</div>
				</section>

				<div class="h-px bg-espresso-700"></div>

				<!-- Connection info -->
				<section class="space-y-3">
					<span class="text-[10px] font-bold uppercase tracking-widest text-espresso-500">Connection</span>
					<div class="space-y-2">
						<div class="flex items-center justify-between text-sm">
							<span class="text-espresso-400">Transport</span>
							<span class="text-espresso-200 text-xs font-medium">WebSocket</span>
						</div>
						<div class="flex items-center justify-between text-sm">
							<span class="text-espresso-400">Encryption</span>
							<span class="text-green-400 text-xs font-medium">TLS 1.3</span>
						</div>
					</div>
				</section>
			</div>
		{:else}
			<div class="flex-1 overflow-y-auto py-4 flex flex-col gap-6">
				<!-- Channels -->
				<section>
					<div class="flex items-center justify-between px-4 mb-2">
						<span class="text-[10px] font-semibold uppercase tracking-wider text-espresso-500">Channels</span>
						<button
							class="text-espresso-500 hover:text-espresso-200 transition-colors"
							on:click={() => showCreate = !showCreate}
						>
							<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4"/></svg>
						</button>
					</div>

					{#if showCreate}
						<form on:submit|preventDefault={handleCreate} class="px-3 mb-2">
							<input
								type="text"
								bind:value={newName}
								placeholder="channel-name"
								class="w-full bg-espresso-900 text-sm text-espresso-200 rounded px-3 py-1.5 border border-espresso-700 focus:outline-none focus:ring-1 focus:ring-amber focus:border-amber"
								disabled={creating}
							/>
						</form>
					{/if}

					<nav class="flex flex-col px-2 gap-0.5">
						{#each $channels as ch (ch.id)}
							<a
								href="/channels/{ch.id}"
								class="flex items-center gap-2.5 px-3 py-1.5 rounded text-sm transition-all
									{activeId === ch.id
										? 'bg-espresso-200 text-espresso-800 font-bold shadow-sm'
										: 'text-espresso-400 hover:bg-espresso-700/50'}"
							>
								<span class="text-xs {activeId === ch.id ? 'text-espresso-600' : 'text-espresso-500'}">#</span>
								<span class="truncate">{ch.name}</span>
							</a>
						{/each}

						{#if $channels.length === 0}
							<div class="px-3 py-4 text-center">
								<p class="text-xs text-espresso-500 mb-2">No channels yet</p>
								<button
									on:click={() => showCreate = true}
									class="text-xs text-amber hover:underline"
								>Create your first channel</button>
							</div>
						{/if}
					</nav>
				</section>

				<!-- Members -->
				{#if activeId && channelMembers.length > 0}
					<section>
						<div class="flex items-center justify-between px-4 mb-2">
							<span class="text-[10px] font-semibold uppercase tracking-wider text-espresso-500">Members</span>
						</div>
						<nav class="flex flex-col px-2 gap-0.5">
							{#each channelMembers as member (member.user_id)}
								{@const online = onlineIds.has(member.user_id) || member.user_id === myId}
								<div class="flex items-center gap-2.5 px-3 py-1.5 rounded text-sm {online ? 'text-espresso-300' : 'text-espresso-500 opacity-60'}">
									<div class="relative">
										<div class="w-6 h-6 rounded-md bg-espresso-600 flex items-center justify-center text-[10px] font-bold text-espresso-300">
											{initial(member.username)}
										</div>
										<div class="absolute -bottom-0.5 -right-0.5 w-2.5 h-2.5 rounded-full border-2 border-espresso-800 {online ? 'bg-green-500' : 'bg-espresso-600'}"></div>
									</div>
									<span class="font-medium truncate">{member.username}</span>
								</div>
							{/each}
						</nav>
					</section>
				{/if}
			</div>
		{/if}

		<!-- Footer -->
		<div class="p-3 border-t border-espresso-700/50">
			<button
				on:click={logout}
				class="w-full flex items-center justify-center gap-2 py-2 text-espresso-500 hover:text-espresso-200 text-xs transition-colors"
			>
				<svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1"/></svg>
				Sign out
			</button>
		</div>
	</aside>
</div>
