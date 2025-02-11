<script lang="ts">
	import { createEventDispatcher } from 'svelte';

	export let blockId: string;
	export let content: string;
	export let focused = false;

	const dispatch = createEventDispatcher<{
		update: { blockId: string; text: string };
		enter: { blockId: string };
		delete: { blockId: string };
		focus: { blockId: string };
	}>();

	let el: HTMLDivElement;
	let copied = false;

	async function copyCode() {
		const code = el?.textContent || content;
		try {
			await navigator.clipboard.writeText(code);
			copied = true;
			setTimeout(() => { copied = false; }, 1500);
		} catch {}
	}

	function handleInput() {
		dispatch('update', { blockId, text: el.textContent || '' });
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' && e.shiftKey && e.ctrlKey) {
			e.preventDefault();
			dispatch('enter', { blockId });
			return;
		}
		if (e.key === 'Backspace' && (el.textContent || '') === '') {
			e.preventDefault();
			dispatch('delete', { blockId });
		}
	}

	function handleFocus() {
		dispatch('focus', { blockId });
	}

	$: if (focused && el) {
		el.focus();
	}
</script>

<div class="bg-espresso-950 border border-espresso-700 relative group my-1">
	<div class="flex justify-between items-center px-4 py-2 border-b border-espresso-700">
		<span class="text-[10px] uppercase tracking-widest text-espresso-500">code</span>
		<button on:click={copyCode} class="text-espresso-600 hover:text-espresso-300 transition-colors opacity-0 group-hover:opacity-100 flex items-center gap-1" title="Copy code">
			{#if copied}
				<svg class="w-4 h-4 text-green-400" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"/></svg>
				<span class="text-[10px] text-green-400">Copied</span>
			{:else}
				<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 16H6a2 2 0 01-2-2V6a2 2 0 012-2h8a2 2 0 012 2v2m-6 12h8a2 2 0 002-2v-8a2 2 0 00-2-2h-8a2 2 0 00-2 2v8a2 2 0 002 2z"/></svg>
			{/if}
		</button>
	</div>
	<div
		bind:this={el}
		contenteditable="true"
		class="outline-none p-4 text-sm text-emerald-400 font-mono min-h-[2em] whitespace-pre-wrap leading-6 focus:ring-0"
		on:input={handleInput}
		on:keydown={handleKeydown}
		on:focus={handleFocus}
		role="textbox"
		tabindex="0"
	>{content}</div>
</div>
