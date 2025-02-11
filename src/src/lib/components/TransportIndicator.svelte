<script lang="ts">
	import { p2p } from '../webrtc/manager';

	const transportStore = p2p.transport;
	$: mode = $transportStore;
</script>

<div
	class="flex h-7 items-center justify-center border px-3 gap-1.5
		{mode === 'p2p' ? 'border-green-600/50 text-green-400' : 'border-espresso-700 text-espresso-500'}"
	title="Presence via {mode === 'p2p' ? 'peer-to-peer' : 'server relay'}"
>
	{#if mode === 'p2p'}
		<svg class="w-3 h-3" viewBox="0 0 16 16" fill="currentColor">
			<circle cx="4" cy="8" r="2" />
			<circle cx="12" cy="8" r="2" />
			<line x1="6" y1="8" x2="10" y2="8" stroke="currentColor" stroke-width="1.5" />
		</svg>
	{:else}
		<svg class="w-3 h-3" viewBox="0 0 16 16" fill="currentColor">
			<circle cx="8" cy="4" r="2" />
			<circle cx="4" cy="12" r="1.5" />
			<circle cx="12" cy="12" r="1.5" />
			<line x1="8" y1="6" x2="4" y2="10.5" stroke="currentColor" stroke-width="1" />
			<line x1="8" y1="6" x2="12" y2="10.5" stroke="currentColor" stroke-width="1" />
		</svg>
	{/if}
	<span class="text-[10px] uppercase tracking-widest font-bold">
		{mode === 'p2p' ? 'P2P' : 'Server'}
	</span>
</div>
