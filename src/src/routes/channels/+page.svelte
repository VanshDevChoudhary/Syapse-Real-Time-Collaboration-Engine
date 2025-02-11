<script lang="ts">
	import { channels } from '$lib/stores/channels';
	import { goto } from '$app/navigation';
	import SynapseLogo from '$lib/components/SynapseLogo.svelte';

	let joinId = '';

	async function handleJoin() {
		if (!joinId.trim()) return;
		try {
			await channels.join(joinId.trim());
			goto(`/channels/${joinId.trim()}`);
		} catch {
			// not found or already joined
		}
		joinId = '';
	}
</script>

<div class="flex-1 flex flex-col bg-espresso-900">
	<!-- Main Content -->
	<main class="flex-1 flex flex-col items-center justify-center px-4 max-w-4xl mx-auto w-full">
		<div class="w-full flex flex-col items-center animate-fade-in">
			<!-- Icon -->
			<div class="mb-12 relative">
				<div class="w-24 h-24 border border-espresso-200/20 flex items-center justify-center relative">
					<div class="absolute inset-0 border border-espresso-200/5 scale-125"></div>
					<SynapseLogo size={40} showText={false} />
				</div>
			</div>

			<!-- Typography -->
			<div class="text-center space-y-4 mb-16">
				<h1 class="text-3xl font-light tracking-tight text-espresso-200">Welcome to your workspace</h1>
				<p class="text-espresso-500 max-w-md mx-auto text-sm leading-relaxed tracking-wide">
					The silence is your canvas. Connect with your team by entering a unique channel identifier below.
				</p>
			</div>

			<!-- Join Input -->
			<div class="w-full max-w-lg">
				<form on:submit|preventDefault={handleJoin} class="relative group">
					<div class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none">
						<svg class="w-5 h-5 text-espresso-500 group-focus-within:text-amber transition-colors" fill="none" stroke="currentColor" viewBox="0 0 24 24">
							<path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M15 7a2 2 0 012 2m4 0a6 6 0 01-7.743 5.743L11 17H9v2H7v2H4a1 1 0 01-1-1v-2.586a1 1 0 01.293-.707l5.964-5.964A6 6 0 1121 9z"/>
						</svg>
					</div>
					<input
						type="text"
						bind:value={joinId}
						placeholder="Enter Channel ID to Join"
						class="w-full bg-transparent border-espresso-200/20 border-x-0 border-t-0 border-b py-4 pl-12 pr-24 text-espresso-200 placeholder:text-espresso-600 focus:ring-0 focus:border-amber transition-all text-lg font-light tracking-wide"
					/>
					<div class="absolute inset-y-0 right-0 flex items-center pr-2">
						<button
							type="submit"
							class="bg-amber/10 hover:bg-amber text-amber hover:text-espresso-900 px-4 py-2 text-xs uppercase tracking-widest transition-all font-medium"
						>Join</button>
					</div>
				</form>

				<div class="mt-8 flex justify-between items-center px-1">
					<span class="text-[10px] uppercase tracking-[0.3em] text-espresso-500/50">Secure Connection Required</span>
					<span class="text-[10px] uppercase tracking-[0.3em] text-amber cursor-pointer hover:underline underline-offset-4">Create Channel</span>
				</div>
			</div>
		</div>
	</main>

	<!-- Status Bar -->
	<footer class="p-6 flex justify-between items-end border-t border-espresso-200/5">
		<div class="flex gap-12">
			<div class="space-y-1">
				<p class="text-[10px] uppercase tracking-[0.2em] text-espresso-500/50">Network</p>
				<p class="text-xs tracking-widest text-amber">Encrypted</p>
			</div>
			<div class="space-y-1">
				<p class="text-[10px] uppercase tracking-[0.2em] text-espresso-500/50">Status</p>
				<p class="text-xs tracking-widest text-espresso-200">Ready</p>
			</div>
		</div>
		<p class="text-[10px] uppercase tracking-[0.4em] text-espresso-600/30">Synapse v2.4</p>
	</footer>
</div>
