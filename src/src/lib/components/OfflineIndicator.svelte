<script lang="ts">
	import { ws } from '../stores/websocket';
	import { isOnline, queueSize } from '../stores/offline';

	const connectedStore = ws.connected;
	let pending = 0;
	let syncing = false;

	$: connected = $connectedStore;
	$: offline = !$isOnline || !connected;

	$: if (!offline && syncing) {
		queueSize().then(n => {
			pending = n;
			if (n === 0) syncing = false;
		});
	}

	$: if (offline) {
		syncing = true;
		queueSize().then(n => { pending = n; });
	}
</script>

{#if offline}
	<div class="flex items-center gap-1.5 text-xs text-yellow-400 px-2 py-1 rounded bg-yellow-900/20">
		<span class="w-2 h-2 rounded-full bg-yellow-400 animate-pulse"></span>
		Offline{#if pending > 0} &middot; {pending} pending{/if}
	</div>
{:else if syncing && pending > 0}
	<div class="flex items-center gap-1.5 text-xs text-blue-400 px-2 py-1 rounded bg-blue-900/20">
		<svg class="w-3 h-3 animate-spin" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2">
			<path d="M8 2a6 6 0 015.2 3" stroke-linecap="round" />
		</svg>
		Syncing {pending} ops...
	</div>
{/if}
