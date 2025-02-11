<script lang="ts">
	import { presenceStore, getUserColor } from '$lib/stores/presence';

	const { members } = presenceStore;

	$: memberList = Array.from($members.values());

	function initials(name: string): string {
		return name.charAt(0).toUpperCase();
	}
</script>

{#if memberList.length > 0}
	<div class="flex items-center -space-x-2">
		{#each memberList.slice(0, 5) as member (member.user_id)}
			{@const color = getUserColor(member.user_id)}
			<div
				class="w-8 h-8 rounded-full flex items-center justify-center text-[10px] font-bold border-2 border-espresso-900 relative"
				style="background-color: {color}; color: white"
				title="{member.username}{member.typing ? ' (typing)' : ''}"
			>
				{initials(member.username)}
				{#if member.typing}
					<span class="absolute -bottom-0.5 -right-0.5 w-2.5 h-2.5 rounded-full bg-green-400 animate-pulse border border-espresso-900"></span>
				{/if}
			</div>
		{/each}
		{#if memberList.length > 5}
			<div class="w-8 h-8 rounded-full flex items-center justify-center text-[10px] font-bold border-2 border-espresso-900 bg-espresso-700 text-espresso-300">
				+{memberList.length - 5}
			</div>
		{/if}
		<span class="text-xs text-espresso-500 pl-3 italic">
			{memberList.length} {memberList.length === 1 ? 'person' : 'people'} editing now
		</span>
	</div>
{/if}
