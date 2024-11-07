<script lang="ts">
	import { presenceStore, getUserColor, type PresenceMember } from '$lib/stores/presence';

	export let blockId: string;

	const { members } = presenceStore;

	$: blockMembers = Array.from($members.values()).filter(
		m => m.cursor?.block_id === blockId
	);

	$: selectedBy = Array.from($members.values()).filter(
		m => m.selection && (m.selection.start.block_id === blockId || m.selection.end.block_id === blockId)
	);
</script>

{#if blockMembers.length > 0}
	<div class="absolute -left-6 top-0 flex flex-col gap-0.5 z-10">
		{#each blockMembers as member (member.user_id)}
			{@const color = getUserColor(member.user_id)}
			<div class="flex items-center gap-1">
				<div
					class="w-0.5 h-5 rounded-full"
					style="background-color: {color}"
				></div>
				<span
					class="text-[10px] font-medium px-1 py-0.5 rounded whitespace-nowrap leading-none"
					style="background-color: {color}20; color: {color}"
				>{member.username}</span>
			</div>
		{/each}
	</div>
{/if}

{#if selectedBy.length > 0}
	{#each selectedBy as member (member.user_id)}
		{@const color = getUserColor(member.user_id)}
		<div
			class="absolute inset-0 rounded pointer-events-none"
			style="background-color: {color}10; border-left: 2px solid {color}40"
		></div>
	{/each}
{/if}
