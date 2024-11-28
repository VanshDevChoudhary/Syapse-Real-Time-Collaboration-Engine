<script lang="ts">
	import { page } from '$app/stores';
	import { onDestroy, onMount } from 'svelte';
	import { documentStore } from '$lib/stores/document';
	import { presenceStore } from '$lib/stores/presence';
	import { isOnline } from '$lib/stores/offline';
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
		<div class="flex-1 flex items-center justify-center">
			<p class="text-gray-500">Loading document...</p>
		</div>
	{:else}
		<div class="flex-1 overflow-y-auto">
			<DocumentEditor />
		</div>
	{/if}
</div>
