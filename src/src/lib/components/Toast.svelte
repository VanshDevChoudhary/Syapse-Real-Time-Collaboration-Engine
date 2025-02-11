<script lang="ts">
	import { toasts } from '$lib/stores/toast';
</script>

<div class="fixed bottom-4 right-4 z-50 flex flex-col gap-3 max-w-sm">
	{#each $toasts as toast (toast.id)}
		<div
			class="card px-4 py-3.5 text-sm animate-slide-in border-l-2
				{toast.type === 'error'
					? 'border-l-red-500'
					: toast.type === 'success'
						? 'border-l-green-500'
						: 'border-l-amber'}"
		>
			<div class="flex items-start justify-between gap-3">
				<div class="flex items-start gap-3">
					{#if toast.type === 'error'}
						<div class="w-5 h-5 rounded-full bg-red-500/20 flex items-center justify-center mt-0.5 shrink-0">
							<div class="w-2 h-2 rounded-full bg-red-500"></div>
						</div>
					{:else if toast.type === 'success'}
						<div class="w-5 h-5 rounded-full bg-green-500/20 flex items-center justify-center mt-0.5 shrink-0">
							<svg class="w-3 h-3 text-green-500" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7"/></svg>
						</div>
					{:else}
						<div class="w-5 h-5 rounded-full bg-amber/20 flex items-center justify-center mt-0.5 shrink-0">
							<div class="w-2 h-2 rounded-full bg-amber"></div>
						</div>
					{/if}
					<span class="text-espresso-200">{toast.message}</span>
				</div>
				<button
					on:click={() => toasts.dismiss(toast.id)}
					class="text-espresso-500 hover:text-espresso-200 text-lg leading-none shrink-0 mt-0.5"
				>&times;</button>
			</div>
		</div>
	{/each}
</div>

<style>
	@keyframes slide-in {
		from { transform: translateX(100%); opacity: 0; }
		to { transform: translateX(0); opacity: 1; }
	}
	.animate-slide-in {
		animation: slide-in 0.25s ease-out;
	}
</style>
