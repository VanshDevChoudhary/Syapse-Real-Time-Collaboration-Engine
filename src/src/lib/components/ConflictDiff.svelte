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
			// swallow
		} finally {
			resolving = false;
		}
	}

	function keepMine() { resolve(conflict.version_a); }
	function keepTheirs() { resolve(conflict.version_b); }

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

<div class="border border-amber rounded overflow-hidden bg-espresso-800 shadow-2xl my-4">
	<!-- Conflict header -->
	<div class="bg-amber/10 border-b border-amber/20 px-6 py-3 flex items-center justify-between">
		<div class="flex items-center gap-2 text-amber font-bold text-xs uppercase tracking-tight">
			<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z"/></svg>
			Conflict Detected
		</div>
		<div class="text-[10px] text-amber/70 font-mono">
			BLOCK: {conflict.block_id.slice(0, 8)}
		</div>
	</div>

	<!-- Side by side -->
	<div class="grid grid-cols-1 md:grid-cols-2 divide-y md:divide-y-0 md:divide-x divide-espresso-700">
		<!-- Mine -->
		<div class="p-6">
			<div class="flex items-center justify-between mb-4">
				<span class="text-xs font-bold uppercase tracking-widest text-espresso-500">Mine</span>
				<span class="text-[10px] bg-espresso-900 text-espresso-400 px-2 py-0.5">Local</span>
			</div>
			<div class="bg-espresso-900/50 p-4 border border-espresso-700 text-sm leading-relaxed text-espresso-300">
				{conflict.version_a}
			</div>
			<button
				on:click={keepMine}
				disabled={resolving}
				class="mt-5 w-full py-2.5 px-4 bg-espresso-100 text-espresso-900 font-bold text-sm hover:bg-white transition-colors disabled:opacity-50"
			>Keep Mine</button>
		</div>

		<!-- Theirs -->
		<div class="p-6">
			<div class="flex items-center justify-between mb-4">
				<span class="text-xs font-bold uppercase tracking-widest text-orange-700">Theirs</span>
				<span class="text-[10px] bg-orange-900/20 text-orange-600 px-2 py-0.5">Remote</span>
			</div>
			<div class="bg-espresso-900/50 p-4 border border-espresso-700 text-sm leading-relaxed text-espresso-300">
				{conflict.version_b}
			</div>
			<button
				on:click={keepTheirs}
				disabled={resolving}
				class="mt-5 w-full py-2.5 px-4 bg-espresso-800 border border-espresso-700 text-espresso-300 font-bold text-sm hover:bg-espresso-700 transition-colors disabled:opacity-50"
			>Keep Theirs</button>
		</div>
	</div>

	<!-- Manual merge -->
	{#if showEdit}
		<div class="px-6 py-4 border-t border-espresso-700 bg-espresso-900/50">
			<textarea
				bind:value={editedContent}
				rows="4"
				class="w-full bg-espresso-900 text-sm text-espresso-200 p-3 border border-espresso-700 focus:outline-none focus:ring-1 focus:ring-amber focus:border-amber resize-none font-mono"
			></textarea>
			<button
				on:click={submitEdit}
				disabled={resolving}
				class="mt-2 px-4 py-2 text-xs font-bold uppercase tracking-widest bg-amber text-espresso-900 hover:bg-amber-hover disabled:opacity-50 transition-colors"
			>Save Merge</button>
		</div>
	{/if}

	<!-- Footer actions -->
	<div class="bg-espresso-900 px-6 py-3 flex items-center justify-center gap-4 border-t border-espresso-700">
		{#if !showEdit}
			<button
				on:click={startEdit}
				disabled={resolving}
				class="text-xs text-espresso-500 hover:text-espresso-300 flex items-center gap-1.5 transition-colors disabled:opacity-50"
			>
				<svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"/></svg>
				Manual Merge
			</button>
			<div class="h-4 w-px bg-espresso-700"></div>
		{/if}
		<button class="text-xs text-espresso-500 hover:text-espresso-300 transition-colors">
			Discard All Changes
		</button>
	</div>
</div>
