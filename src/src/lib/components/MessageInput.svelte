<script lang="ts">
	import { messageStore } from '$lib/stores/messages';

	let text = '';
	let typingTimeout: ReturnType<typeof setTimeout> | null = null;

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' && !e.shiftKey) {
			e.preventDefault();
			send();
			return;
		}

		// typing indicator
		messageStore.sendTyping(true);
		if (typingTimeout) clearTimeout(typingTimeout);
		typingTimeout = setTimeout(() => {
			messageStore.sendTyping(false);
		}, 2000);
	}

	function send() {
		if (!text.trim()) return;
		messageStore.sendMessage(text);
		text = '';
		if (typingTimeout) {
			clearTimeout(typingTimeout);
			typingTimeout = null;
		}
		messageStore.sendTyping(false);
	}
</script>

<div class="border-t border-gray-800 p-3">
	<div class="flex gap-2">
		<input
			type="text"
			bind:value={text}
			on:keydown={handleKeydown}
			placeholder="Type a message..."
			class="flex-1 bg-gray-800 text-gray-200 text-sm rounded-lg px-4 py-2.5
				placeholder-gray-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
		/>
		<button
			on:click={send}
			disabled={!text.trim()}
			class="px-4 py-2 bg-blue-600 text-white text-sm font-medium rounded-lg
				hover:bg-blue-500 disabled:opacity-40 disabled:cursor-not-allowed transition-colors"
		>Send</button>
	</div>
</div>
