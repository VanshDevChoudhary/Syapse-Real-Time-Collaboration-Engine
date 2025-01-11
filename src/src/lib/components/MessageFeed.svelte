<script lang="ts">
	import { afterUpdate } from 'svelte';
	import { messageStore } from '$lib/stores/messages';
	import { auth } from '$lib/stores/auth';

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
</script>

<div
	bind:this={container}
	on:scroll={checkScroll}
	class="flex-1 overflow-y-auto px-4 py-2 space-y-1"
>
	{#if $loading}
		<div class="space-y-3 py-3">
			{#each [0, 1, 2, 3, 4, 5] as i (i)}
				<div class="flex items-start gap-2 px-2">
					<div class="w-8 h-8 rounded-full bg-gray-800 animate-pulse flex-shrink-0"></div>
					<div class="flex-1 space-y-1.5">
						<div class="flex gap-2">
							<div class="h-3 w-16 bg-gray-800 rounded animate-pulse"></div>
							<div class="h-3 w-10 bg-gray-800/50 rounded animate-pulse"></div>
						</div>
						<div class="h-3 bg-gray-800 rounded animate-pulse" style="width: {50 + Math.random() * 40}%"></div>
					</div>
				</div>
			{/each}
		</div>
	{/if}

	{#each $messages as msg (msg.message_id)}
		{@const isOwn = msg.user_id === $auth.user?.id}
		<div class="group flex items-start gap-2 py-0.5 hover:bg-gray-900/50 rounded px-2 -mx-2">
			<div class="w-8 h-8 rounded-full bg-gray-700 flex items-center justify-center text-xs font-medium text-gray-300 flex-shrink-0 mt-0.5">
				{msg.username.charAt(0).toUpperCase()}
			</div>
			<div class="min-w-0">
				<div class="flex items-baseline gap-2">
					<span class="text-sm font-medium {isOwn ? 'text-blue-400' : 'text-gray-200'}">{msg.username}</span>
					<span class="text-xs text-gray-600">{formatTime(msg.created_at)}</span>
				</div>
				<p class="text-sm text-gray-300 break-words">{msg.content}</p>
			</div>
		</div>
	{/each}

	{#if !$loading && $messages.length === 0}
		<div class="text-center text-gray-600 text-sm py-8">No messages yet. Say something!</div>
	{/if}
</div>
