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

	let el: HTMLPreElement;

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
		// Allow normal Enter for newlines inside code
	}

	function handleFocus() {
		dispatch('focus', { blockId });
	}

	$: if (focused && el) {
		el.focus();
	}
</script>

<pre
	bind:this={el}
	contenteditable="true"
	class="outline-none py-2 px-3 text-sm text-green-300 bg-gray-900 border border-gray-700 rounded-md font-mono min-h-[2em] whitespace-pre-wrap focus:border-gray-600 transition-colors"
	on:input={handleInput}
	on:keydown={handleKeydown}
	on:focus={handleFocus}
	role="textbox"
	tabindex="0"
>{content}</pre>
