<script lang="ts">
	import { toasts } from '$lib/stores/toast';
</script>

<div class="fixed bottom-4 right-4 z-50 flex flex-col gap-2 max-w-sm">
	{#each $toasts as toast (toast.id)}
		<div
			class="px-4 py-2.5 rounded-lg shadow-lg text-sm animate-slide-in
				{toast.type === 'error' ? 'bg-red-500/90 text-white' : 'bg-gray-700 text-gray-100'}"
		>
			<div class="flex items-center justify-between gap-3">
				<span>{toast.message}</span>
				<button
					on:click={() => toasts.dismiss(toast.id)}
					class="text-white/60 hover:text-white text-lg leading-none"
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
		animation: slide-in 0.2s ease-out;
	}
</style>
