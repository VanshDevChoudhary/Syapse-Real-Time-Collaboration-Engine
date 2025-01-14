<script lang="ts">
	import { page } from '$app/stores';
	import { onDestroy, onMount } from 'svelte';
	import { documentStore } from '$lib/stores/document';
	import { presenceStore } from '$lib/stores/presence';
	import { p2p } from '$lib/webrtc/manager';
	import DocumentEditor from '$lib/components/DocumentEditor.svelte';
	import PresenceAvatars from '$lib/components/PresenceAvatars.svelte';
	import TransportIndicator from '$lib/components/TransportIndicator.svelte';
	import OfflineIndicator from '$lib/components/OfflineIndicator.svelte';

	const { title, version, loading } = documentStore;

	$: docId = $page.params.id;

	$: if (docId) {
		documentStore.joinDocument(docId);
		presenceStore.join('doc:' + docId);
		p2p.setRoom('doc:' + docId);
	}

	onMount(() => {
		p2p.init();
	});

	onDestroy(() => {
		documentStore.leaveDocument();
		presenceStore.leave();
		p2p.destroy();
	});
</script>

<div class="flex-1 flex flex-col min-h-0">
	<div class="border-b border-gray-800 px-4 py-3 flex items-center justify-between">
		<div class="flex items-center gap-2">
			<span class="text-gray-500 text-sm">doc</span>
			<h2 class="font-semibold text-gray-200">
				{$title || 'Loading...'}
			</h2>
		</div>
		<div class="flex items-center gap-3 text-xs">
			<PresenceAvatars />
			<TransportIndicator />
			<OfflineIndicator />
			<span class="text-gray-600">v{$version}</span>
		</div>
	</div>

	{#if $loading}
		<div class="flex-1 max-w-3xl mx-auto py-6 px-4 w-full">
			<div class="space-y-4">
				<div class="h-7 bg-gray-800 rounded animate-pulse w-2/5"></div>
				{#each [0, 1, 2, 3] as i (i)}
					<div class="space-y-2">
						<div class="h-4 bg-gray-800/70 rounded animate-pulse" style="width: {60 + Math.random() * 35}%"></div>
						<div class="h-4 bg-gray-800/50 rounded animate-pulse" style="width: {40 + Math.random() * 50}%"></div>
					</div>
				{/each}
				<div class="h-24 bg-gray-800/40 rounded-lg animate-pulse"></div>
				<div class="space-y-2">
					<div class="h-4 bg-gray-800/70 rounded animate-pulse w-3/4"></div>
					<div class="h-4 bg-gray-800/50 rounded animate-pulse w-1/2"></div>
				</div>
			</div>
		</div>
	{:else}
		<div class="flex-1 overflow-y-auto">
			<DocumentEditor />
		</div>
	{/if}
</div>
