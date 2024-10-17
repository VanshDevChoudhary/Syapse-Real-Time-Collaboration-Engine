<script lang="ts">
	import { createEventDispatcher } from 'svelte';
	import type { ConflictMarker } from '$lib/stores/document';
	import { api } from '$lib/api';

	export let conflict: ConflictMarker;

	const dispatch = createEventDispatcher<{
		resolved: { conflictId: string };
	}>();

	let resolving = false;
	let editedContent = '';
	let showEdit = false;

	async function resolve(resolution: string) {
		resolving = true;
		try {
			await api(`/documents/${conflict.document_id}/conflicts/${conflict.conflict_id}/resolve`, {
				method: 'POST',
				body: JSON.stringify({ resolution }),
			});
			dispatch('resolved', { conflictId: conflict.conflict_id });
		} catch {
			// swallow for now
		} finally {
			resolving = false;
		}
	}

	function keepMine() {
		resolve(conflict.version_a);
	}

	function keepTheirs() {
		resolve(conflict.version_b);
	}

	function startEdit() {
		editedContent = conflict.version_a;
		showEdit = true;
	}

	function submitEdit() {
		if (editedContent.trim()) {
			resolve(editedContent.trim());
		}
		showEdit = false;
	}
</script>

<div class="border border-yellow-600/40 rounded-lg bg-yellow-950/20 p-3 my-2">
	<div class="flex items-center gap-2 mb-2">
		<span class="text-yellow-400 text-xs font-medium uppercase tracking-wide">Conflict</span>
		<span class="text-gray-500 text-xs">Block: {conflict.block_id.slice(0, 8)}...</span>
	</div>

	<div class="grid grid-cols-2 gap-3 mb-3">
		<div class="bg-gray-900 rounded p-2 border border-gray-700">
			<div class="text-xs text-gray-500 mb-1">Version A</div>
			<div class="text-sm text-gray-300 whitespace-pre-wrap">{conflict.version_a}</div>
		</div>
		<div class="bg-gray-900 rounded p-2 border border-gray-700">
			<div class="text-xs text-gray-500 mb-1">Version B</div>
			<div class="text-sm text-gray-300 whitespace-pre-wrap">{conflict.version_b}</div>
		</div>
	</div>

	{#if showEdit}
		<div class="mb-3">
			<textarea
				bind:value={editedContent}
				rows="3"
				class="w-full bg-gray-900 text-sm text-gray-200 rounded px-2 py-1.5 border border-gray-700 focus:outline-none focus:border-blue-500 resize-none"
			></textarea>
			<button
				on:click={submitEdit}
				disabled={resolving}
				class="mt-1 px-3 py-1 text-xs bg-blue-600 text-white rounded hover:bg-blue-500 disabled:opacity-50"
			>Save merge</button>
		</div>
	{/if}

	<div class="flex gap-2">
		<button
			on:click={keepMine}
			disabled={resolving}
			class="px-3 py-1 text-xs bg-gray-700 text-gray-200 rounded hover:bg-gray-600 disabled:opacity-50"
		>Keep mine</button>
		<button
			on:click={keepTheirs}
			disabled={resolving}
			class="px-3 py-1 text-xs bg-gray-700 text-gray-200 rounded hover:bg-gray-600 disabled:opacity-50"
		>Keep theirs</button>
		{#if !showEdit}
			<button
				on:click={startEdit}
				disabled={resolving}
				class="px-3 py-1 text-xs bg-gray-700 text-gray-200 rounded hover:bg-gray-600 disabled:opacity-50"
			>Edit merge</button>
		{/if}
	</div>
</div>
