<script lang="ts">
	import { browser } from '$app/environment';
	import { goto } from '$app/navigation';
	import { auth } from '$lib/stores/auth';
	import SynapseLogo from '$lib/components/SynapseLogo.svelte';

	$: if (browser && $auth.user) {
		goto('/channels');
	}

	let entered = false;

	function handleEnter() {
		entered = true;
		setTimeout(() => goto('/login'), 400);
	}
</script>

<div class="relative flex min-h-screen w-full flex-col overflow-hidden bg-espresso-900">
	<!-- Grid overlay -->
	<div
		class="fixed inset-0 pointer-events-none opacity-[0.04] z-0"
		style="background-image: linear-gradient(#E7E5E4 1px, transparent 1px), linear-gradient(90deg, #E7E5E4 1px, transparent 1px); background-size: 80px 80px;"
	></div>

	<!-- Ambient glow -->
	<div class="fixed inset-0 pointer-events-none z-0">
		<div class="absolute top-1/2 left-1/2 -translate-x-1/2 -translate-y-1/2 w-[600px] h-[600px] bg-amber/10 rounded-full blur-[150px]"></div>
	</div>

	<!-- Nav -->
	<nav class="relative z-10 flex items-center justify-between px-8 py-6 max-w-7xl mx-auto w-full">
		<SynapseLogo size={28} showText={false} />
		<div class="flex gap-8">
			<a class="text-[10px] uppercase tracking-[0.2em] text-espresso-400 hover:text-amber transition-colors" href="/channels">Workspace</a>
			<a class="text-[10px] uppercase tracking-[0.2em] text-espresso-400 hover:text-amber transition-colors" href="/login">Sign In</a>
		</div>
	</nav>

	<!-- Hero -->
	<main class="relative z-10 flex-1 flex flex-col items-center justify-center px-4 {entered ? 'opacity-0 scale-95 transition-all duration-500' : ''}">
		<div class="flex flex-col items-center max-w-[960px] w-full animate-fade-in">
			<div class="mb-8">
				<SynapseLogo size={56} showText={false} />
			</div>

			<h1 class="text-espresso-200 tracking-[0.25em] text-[48px] md:text-[84px] font-normal leading-none font-serif uppercase mb-6 text-center">
				SYNAPSE
			</h1>

			<div class="w-24 md:w-32 h-[1px] bg-espresso-700 mx-auto mb-12"></div>

			<p class="text-[11px] uppercase tracking-[0.4em] text-espresso-500 mb-10 leading-relaxed text-center">
				Real-Time Collaboration Engine<br />
				Chat &middot; Documents &middot; CRDT Sync
			</p>

			<button
				on:click={handleEnter}
				class="group relative flex items-center justify-center px-10 py-4 border border-espresso-700 hover:border-amber transition-all duration-500 overflow-hidden"
			>
				<span class="relative z-10 text-[10px] uppercase tracking-[0.3em] font-medium group-hover:text-espresso-900 transition-colors duration-300">
					Enter Experience
				</span>
				<div class="absolute inset-0 bg-amber translate-y-full group-hover:translate-y-0 transition-transform duration-300 ease-out"></div>
			</button>

			<!-- Feature pills -->
			<div class="mt-16 flex flex-wrap justify-center gap-3">
				{#each ['WebSocket', 'CRDT', 'WebRTC P2P', 'Offline-First', 'Conflict Resolution'] as tag}
					<span class="text-[9px] uppercase tracking-[0.15em] text-espresso-500 border border-espresso-700/50 px-3 py-1.5">
						{tag}
					</span>
				{/each}
			</div>
		</div>
	</main>

	<!-- Footer -->
	<footer class="relative z-10 px-8 py-8 flex flex-col md:flex-row justify-between items-center w-full max-w-7xl mx-auto border-t border-espresso-700/30">
		<div class="text-[9px] uppercase tracking-widest text-espresso-600 mb-4 md:mb-0">
			Synapse &mdash; Real-Time Collaboration Engine
		</div>
		<div class="flex gap-6">
			<a href="https://github.com" class="flex items-center gap-1 group cursor-pointer">
				<span class="text-[9px] uppercase tracking-widest text-espresso-500 group-hover:text-amber transition-colors">GitHub</span>
				<svg class="w-3 h-3 text-espresso-500 group-hover:text-amber transition-colors" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 17L17 7M17 7H7M17 7v10"/></svg>
			</a>
			<a href="/login" class="flex items-center gap-1 group cursor-pointer">
				<span class="text-[9px] uppercase tracking-widest text-espresso-500 group-hover:text-amber transition-colors">Sign In</span>
				<svg class="w-3 h-3 text-espresso-500 group-hover:text-amber transition-colors" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M7 17L17 7M17 7H7M17 7v10"/></svg>
			</a>
		</div>
	</footer>
</div>
