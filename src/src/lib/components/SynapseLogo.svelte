<script lang="ts">
	export let size: number = 32;
	export let showText: boolean = true;
	export let textClass: string = 'text-xl font-bold tracking-tight text-espresso-100';
</script>

<div class="flex items-center gap-2.5">
	<svg width={size} height={size} viewBox="0 0 100 100" fill="none" xmlns="http://www.w3.org/2000/svg">
		<path d="M68 30C68 30 60.5 24 50 24C39.5 24 32 30 32 30V42C32 42 39.5 36 50 36C60.5 36 68 42 68 42V54C68 54 60.5 60 50 60C39.5 60 32 54 32 54" stroke="#E7E5E4" stroke-width="6" stroke-linecap="round"/>
		<path d="M32 70C32 70 39.5 76 50 76C60.5 76 68 70 68 70V58C68 58 60.5 64 50 64C39.5 64 32 58 32 58V46C32 46 39.5 40 50 40C60.5 40 68 46 68 46" stroke="#F5F5F4" stroke-width="6" stroke-linecap="round"/>
	</svg>
	{#if showText}
		<span class={textClass}>Synapse</span>
	{/if}
</div>
