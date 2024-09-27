<script lang="ts">
	import { channels } from '$lib/stores/channels';
	import { goto } from '$app/navigation';

	let joinId = '';

	async function handleJoin() {
		if (!joinId.trim()) return;
		try {
			await channels.join(joinId.trim());
			goto(`/channels/${joinId.trim()}`);
		} catch {
			// channel not found or already joined
		}
		joinId = '';
	}
</script>

<div class="flex-1 flex items-center justify-center">
	<div class="text-center max-w-md px-6">
		<h2 class="text-2xl font-bold text-gray-200 mb-2">Welcome to Synapse</h2>
		<p class="text-gray-500 mb-6">Select a channel from the sidebar or join one by ID.</p>

		<form on:submit|preventDefault={handleJoin} class="flex gap-2 max-w-xs mx-auto">
			<input
				type="text"
				bind:value={joinId}
				placeholder="Channel ID"
				class="flex-1 bg-gray-800 text-sm text-gray-200 rounded px-3 py-2
					placeholder-gray-500 focus:outline-none focus:ring-1 focus:ring-blue-500"
			/>
			<button
				type="submit"
				class="px-4 py-2 bg-gray-700 text-gray-200 text-sm rounded
					hover:bg-gray-600 transition-colors"
			>Join</button>
		</form>
	</div>
</div>
