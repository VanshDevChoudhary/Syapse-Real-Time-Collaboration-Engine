<script lang="ts">
	import { documentStore, type Block } from '$lib/stores/document';
	import { isOnline, queueOp, drainQueue } from '$lib/stores/offline';
	import { presenceStore } from '$lib/stores/presence';
	import ParagraphBlock from './blocks/ParagraphBlock.svelte';
	import HeadingBlock from './blocks/HeadingBlock.svelte';
	import ListBlock from './blocks/ListBlock.svelte';
	import CodeBlock from './blocks/CodeBlock.svelte';
	import ConflictDiff from './ConflictDiff.svelte';
	import PresenceOverlay from './PresenceOverlay.svelte';

	let focusedBlockId: string | null = null;
	let blockTypeMenu: string | null = null;

	const { blocks: blocksStore, conflicts: conflictsStore } = documentStore;
	$: blocks = $blocksStore;
	$: conflicts = $conflictsStore;

	$: blockConflicts = (blockId: string) =>
		conflicts.filter(c => c.block_id === blockId);

	// debounce map to avoid sending every keystroke
	let updateTimers = new Map<string, ReturnType<typeof setTimeout>>();

	function handleUpdate(e: CustomEvent<{ blockId: string; text: string }>) {
		const { blockId, text } = e.detail;

		if (updateTimers.has(blockId)) {
			clearTimeout(updateTimers.get(blockId)!);
		}

		updateTimers.set(blockId, setTimeout(() => {
			updateTimers.delete(blockId);
			const block = blocks.find(b => b.block_id === blockId);
			if (block) {
				documentStore.updateBlock(blockId, block.type, text);
			}
		}, 300));
	}

	function handleEnter(e: CustomEvent<{ blockId: string }>) {
		const newId = documentStore.insertBlock(e.detail.blockId, 'paragraph', '');
		focusedBlockId = newId;
	}

	function handleDelete(e: CustomEvent<{ blockId: string }>) {
		const idx = blocks.findIndex(b => b.block_id === e.detail.blockId);
		documentStore.deleteBlock(e.detail.blockId);
		if (idx > 0) {
			focusedBlockId = blocks[idx - 1].block_id;
		}
	}

	function handleFocus(e: CustomEvent<{ blockId: string }>) {
		focusedBlockId = e.detail.blockId;
		blockTypeMenu = null;
		presenceStore.sendCursor({ block_id: e.detail.blockId, offset: 0 });
	}

	function handleConflictResolved(e: CustomEvent<{ conflictId: string }>) {
		documentStore.resolveConflict(e.detail.conflictId);
	}

	function addBlock(afterId: string, type: string) {
		const newId = documentStore.insertBlock(afterId, type, '');
		focusedBlockId = newId;
		blockTypeMenu = null;
	}

	function showTypeMenu(blockId: string) {
		blockTypeMenu = blockTypeMenu === blockId ? null : blockId;
	}

	function changeBlockType(blockId: string, newType: string) {
		const block = blocks.find(b => b.block_id === blockId);
		if (block) {
			documentStore.updateBlock(blockId, newType, block.content);
		}
		blockTypeMenu = null;
	}

	// reconnect sync
	let wasOffline = false;
	$: if ($isOnline && wasOffline) {
		wasOffline = false;
		drainQueue().then(items => {
			for (const item of items) {
				documentStore.sendOp?.(item.op);
			}
		});
	}
	$: if (!$isOnline) {
		wasOffline = true;
	}
</script>

<div class="max-w-3xl mx-auto py-6 px-4">
	{#if blocks.length === 0}
		<div class="text-center py-12">
			<p class="text-gray-500 mb-3">Empty document</p>
			<button
				on:click={() => addBlock('', 'paragraph')}
				class="px-4 py-2 text-sm bg-blue-600 text-white rounded-lg hover:bg-blue-500"
			>Add first block</button>
		</div>
	{/if}

	{#each blocks as block (block.block_id)}
		<div class="group relative pl-6">
			<PresenceOverlay blockId={block.block_id} />

			<!-- block controls -->
			<div class="absolute -left-4 top-0.5 opacity-0 group-hover:opacity-100 transition-opacity flex gap-0.5">
				<button
					on:click={() => showTypeMenu(block.block_id)}
					class="w-6 h-6 flex items-center justify-center text-gray-600 hover:text-gray-400 rounded text-xs"
					title="Change type"
				>::</button>
				<button
					on:click={() => addBlock(block.block_id, 'paragraph')}
					class="w-6 h-6 flex items-center justify-center text-gray-600 hover:text-gray-400 rounded text-xs"
					title="Add block below"
				>+</button>
			</div>

			<!-- type dropdown -->
			{#if blockTypeMenu === block.block_id}
				<div class="absolute -left-10 top-7 z-10 bg-gray-800 border border-gray-700 rounded-lg shadow-lg py-1 min-w-[120px]">
					{#each ['paragraph', 'heading', 'list', 'code'] as t}
						<button
							on:click={() => changeBlockType(block.block_id, t)}
							class="block w-full text-left px-3 py-1 text-sm text-gray-300 hover:bg-gray-700 capitalize
								{block.type === t ? 'text-blue-400' : ''}"
						>{t}</button>
					{/each}
				</div>
			{/if}

			<!-- block content -->
			{#if block.type === 'heading'}
				<HeadingBlock
					blockId={block.block_id}
					content={block.content}
					focused={focusedBlockId === block.block_id}
					on:update={handleUpdate}
					on:enter={handleEnter}
					on:delete={handleDelete}
					on:focus={handleFocus}
				/>
			{:else if block.type === 'list'}
				<ListBlock
					blockId={block.block_id}
					content={block.content}
					focused={focusedBlockId === block.block_id}
					on:update={handleUpdate}
					on:enter={handleEnter}
					on:delete={handleDelete}
					on:focus={handleFocus}
				/>
			{:else if block.type === 'code'}
				<CodeBlock
					blockId={block.block_id}
					content={block.content}
					focused={focusedBlockId === block.block_id}
					on:update={handleUpdate}
					on:enter={handleEnter}
					on:delete={handleDelete}
					on:focus={handleFocus}
				/>
			{:else}
				<ParagraphBlock
					blockId={block.block_id}
					content={block.content}
					focused={focusedBlockId === block.block_id}
					on:update={handleUpdate}
					on:enter={handleEnter}
					on:delete={handleDelete}
					on:focus={handleFocus}
				/>
			{/if}

			<!-- conflicts for this block -->
			{#each blockConflicts(block.block_id) as conflict (conflict.conflict_id)}
				<ConflictDiff {conflict} on:resolved={handleConflictResolved} />
			{/each}
		</div>
	{/each}
</div>
