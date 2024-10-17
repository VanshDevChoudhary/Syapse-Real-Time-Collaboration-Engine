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

	function handleInput() {
		dispatch('update', { blockId, text: el.textContent || '' });
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' && !e.shiftKey) {
			e.preventDefault();
			dispatch('enter', { blockId });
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

<div
	bind:this={el}
	contenteditable="true"
	class="outline-none py-1 px-1 text-gray-200 min-h-[1.5em] rounded hover:bg-gray-800/30 focus:bg-gray-800/40 transition-colors"
	on:input={handleInput}
	on:keydown={handleKeydown}
	on:focus={handleFocus}
	role="textbox"
	tabindex="0"
>{content}</div>
