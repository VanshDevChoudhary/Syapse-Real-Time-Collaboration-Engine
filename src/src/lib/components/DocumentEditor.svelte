<script lang="ts">
	import { documentStore } from '$lib/stores/document';
	import { isOnline, drainQueue } from '$lib/stores/offline';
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

	const blockTypes = [
		{ key: 'paragraph', label: 'Paragraph', icon: 'M4 6h16M4 12h16M4 18h12' },
		{ key: 'heading', label: 'Heading', icon: 'M7 8h10M7 12h4m1 8l-4-4H5a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v8a2 2 0 01-2 2h-3l-4 4z' },
		{ key: 'list', label: 'List', icon: 'M4 6h16M4 10h16M4 14h16M4 18h16' },
		{ key: 'code', label: 'Code', icon: 'M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4' },
	];
</script>

<div class="max-w-[820px] mx-auto pb-12 px-6">
	{#if blocks.length === 0}
		<div class="text-center py-20">
			<div class="w-20 h-20 border border-dashed border-espresso-700 flex items-center justify-center mx-auto mb-6">
				<svg class="w-8 h-8 text-espresso-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
					<path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M12 9v3m0 0v3m0-3h3m-3 0H9m12 0a9 9 0 11-18 0 9 9 0 0118 0z"/>
				</svg>
			</div>
			<p class="text-espresso-500 mb-4">Empty document</p>
			<button
				on:click={() => addBlock('', 'paragraph')}
				class="px-6 py-2.5 text-sm bg-amber text-espresso-900 font-bold hover:bg-amber-hover transition-colors"
			>Add first block</button>
		</div>
	{/if}

	<div class="space-y-1">
		{#each blocks as block (block.block_id)}
			<div class="group relative pl-10">
				<PresenceOverlay blockId={block.block_id} />

				<!-- Block controls -->
				<div class="absolute left-0 top-1 opacity-0 group-hover:opacity-100 transition-opacity flex items-center gap-0.5">
					<button
						on:click={() => showTypeMenu(block.block_id)}
						class="w-7 h-7 flex items-center justify-center text-espresso-600 hover:text-espresso-300 hover:bg-espresso-800 transition-all"
						title="Change type"
					>
						<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 8V4m0 0h4M4 4l5 5m11-1V4m0 0h-4m4 0l-5 5M4 16v4m0 0h4m-4 0l5-5m11 5l-5-5m5 5v-4m0 4h-4"/></svg>
					</button>
					<button
						on:click={() => addBlock(block.block_id, 'paragraph')}
						class="w-7 h-7 flex items-center justify-center text-espresso-600 hover:text-amber hover:bg-espresso-800 transition-all"
						title="Add block below"
					>
						<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4"/></svg>
					</button>
				</div>

				<!-- Type dropdown -->
				{#if blockTypeMenu === block.block_id}
					<div class="absolute left-0 top-9 z-20 bg-espresso-800 border border-espresso-700 shadow-2xl py-1 min-w-[140px]">
						{#each blockTypes as bt}
							<button
								on:click={() => changeBlockType(block.block_id, bt.key)}
								class="flex items-center gap-2.5 w-full text-left px-3 py-1.5 text-sm transition-colors
									{block.type === bt.key ? 'text-amber bg-amber/10' : 'text-espresso-300 hover:bg-espresso-700'}"
							>
								<svg class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d={bt.icon}/></svg>
								{bt.label}
							</button>
						{/each}
					</div>
				{/if}

				<!-- Block content -->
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

				<!-- Conflicts -->
				{#each blockConflicts(block.block_id) as conflict (conflict.conflict_id)}
					<ConflictDiff {conflict} on:resolved={handleConflictResolved} />
				{/each}
			</div>
		{/each}
	</div>

	<!-- Add block area -->
	{#if blocks.length > 0}
		<button
			on:click={() => addBlock(blocks[blocks.length - 1]?.block_id ?? '', 'paragraph')}
			class="mt-6 w-full p-4 border border-dashed border-espresso-700 flex items-center justify-center gap-2 text-espresso-600 hover:text-amber hover:border-amber/50 transition-colors cursor-pointer"
		>
			<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v3m0 0v3m0-3h3m-3 0H9m12 0a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>
			<span class="text-sm font-medium italic">Add new block...</span>
		</button>
	{/if}
</div>
