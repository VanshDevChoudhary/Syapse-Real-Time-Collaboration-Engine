<script lang="ts">
	import { afterUpdate } from 'svelte';
	import { messageStore } from '$lib/stores/messages';
	import { auth } from '$lib/stores/auth';

	export let searchQuery: string = '';

	const { messages, loading } = messageStore;

	let container: HTMLDivElement;
	let shouldAutoScroll = true;

	function checkScroll() {
		if (!container) return;
		const threshold = 100;
		shouldAutoScroll = container.scrollHeight - container.scrollTop - container.clientHeight < threshold;
	}

	afterUpdate(() => {
		if (shouldAutoScroll && container) {
			container.scrollTop = container.scrollHeight;
		}
	});

	function formatTime(iso: string): string {
		const d = new Date(iso);
		return d.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' });
	}

	function initial(name: string) {
		return name.charAt(0).toUpperCase();
	}

	const avatarBgs = ['bg-blue-500', 'bg-emerald-500', 'bg-purple-500', 'bg-rose-500', 'bg-cyan-500', 'bg-indigo-500'];

	function bgFor(userId: string): string {
		let hash = 0;
		for (let i = 0; i < userId.length; i++) {
			hash = ((hash << 5) - hash) + userId.charCodeAt(i);
		}
		return avatarBgs[Math.abs(hash) % avatarBgs.length];
	}

	$: filtered = searchQuery.trim()
		? $messages.filter(m =>
			m.content.toLowerCase().includes(searchQuery.toLowerCase()) ||
			m.username.toLowerCase().includes(searchQuery.toLowerCase())
		)
		: $messages;
</script>

<div
	bind:this={container}
	on:scroll={checkScroll}
	class="flex-1 overflow-y-auto px-6 py-6 space-y-5"
>
	{#if $loading}
		<div class="space-y-6 py-4">
			{#each [0, 1, 2, 3, 4, 5] as i (i)}
				<div class="flex gap-4 {i % 3 === 0 ? 'flex-row-reverse' : ''}">
					<div class="w-10 h-10 rounded-full bg-espresso-800 animate-pulse shrink-0"></div>
					<div class="flex-1 space-y-2 {i % 3 === 0 ? 'flex flex-col items-end' : ''}">
						<div class="flex gap-3 {i % 3 === 0 ? 'flex-row-reverse' : ''}">
							<div class="h-3 w-20 bg-espresso-800 animate-pulse"></div>
							<div class="h-3 w-12 bg-espresso-800/50 animate-pulse"></div>
						</div>
						<div class="h-16 bg-espresso-800 animate-pulse rounded {i % 3 === 0 ? 'w-3/5' : ''}" style="width: {i % 3 !== 0 ? (50 + Math.random() * 35) + '%' : ''}"></div>
					</div>
				</div>
			{/each}
		</div>
	{/if}

	{#if searchQuery && filtered.length === 0 && !$loading}
		<div class="text-center py-10">
			<p class="text-espresso-500 text-sm">No messages matching "{searchQuery}"</p>
		</div>
	{/if}

	{#each filtered as msg (msg.message_id)}
		{@const isOwn = msg.user_id === $auth.user?.id}

		{#if isOwn}
			<!-- Own message: right-aligned with amber bubble -->
			<div class="flex gap-3 flex-row-reverse group">
				<div class="w-10 h-10 shrink-0 rounded-full bg-amber flex items-center justify-center text-sm font-bold text-espresso-900">
					{initial(msg.username)}
				</div>
				<div class="flex flex-col items-end gap-1 max-w-[70%]">
					<div class="flex items-center gap-3">
						<span class="text-espresso-500 text-[11px] font-medium">{formatTime(msg.created_at)}</span>
						<span class="font-bold text-sm text-amber">You</span>
					</div>
					<div class="bg-amber p-3.5 rounded shadow-lg">
						<p class="text-espresso-900 font-medium leading-relaxed text-sm break-words">{msg.content}</p>
					</div>
				</div>
			</div>
		{:else}
			<!-- Other's message: left-aligned with dark bubble -->
			<div class="flex gap-3 group">
				<div class="w-10 h-10 shrink-0 rounded-full {bgFor(msg.user_id)} flex items-center justify-center text-sm font-bold text-white">
					{initial(msg.username)}
				</div>
				<div class="flex flex-col gap-1 max-w-[70%]">
					<div class="flex items-center gap-3">
						<span class="font-bold text-sm text-espresso-200">{msg.username}</span>
						<span class="text-espresso-500 text-[11px] font-medium">{formatTime(msg.created_at)}</span>
					</div>
					<div class="bg-espresso-800 p-3.5 rounded border border-espresso-700/50">
						<p class="text-espresso-200 leading-relaxed text-sm break-words">{msg.content}</p>
					</div>
				</div>
			</div>
		{/if}
	{/each}

	{#if !$loading && $messages.length === 0}
		<div class="flex flex-col items-center justify-center py-20 text-center">
			<div class="w-16 h-16 border border-espresso-700 flex items-center justify-center mb-6">
				<svg class="w-7 h-7 text-espresso-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
					<path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M8 12h.01M12 12h.01M16 12h.01M21 12c0 4.418-4.03 8-9 8a9.863 9.863 0 01-4.255-.949L3 20l1.395-3.72C3.512 15.042 3 13.574 3 12c0-4.418 4.03-8 9-8s9 3.582 9 8z"/>
				</svg>
			</div>
			<p class="text-espresso-500 text-sm mb-1">No messages yet</p>
			<p class="text-espresso-600 text-xs">Start the conversation.</p>
		</div>
	{/if}
</div>
