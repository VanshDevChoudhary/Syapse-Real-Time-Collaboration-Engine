<script lang="ts">
	import { presenceStore, getUserColor, type PresenceMember } from '$lib/stores/presence';

	const { members } = presenceStore;

	$: memberList = Array.from($members.values());

	function initials(name: string): string {
		return name.charAt(0).toUpperCase();
	}
</script>

{#if memberList.length > 0}
	<div class="flex items-center -space-x-1.5">
		{#each memberList as member (member.user_id)}
			{@const color = getUserColor(member.user_id)}
			<div
				class="w-7 h-7 rounded-full flex items-center justify-center text-xs font-medium border-2 border-gray-900 relative"
				style="background-color: {color}20; color: {color}; border-color: {color}40"
				title="{member.username}{member.typing ? ' (typing)' : ''}"
			>
				{initials(member.username)}
				{#if member.typing}
					<span class="absolute -bottom-0.5 -right-0.5 w-2 h-2 rounded-full bg-green-400 animate-pulse"></span>
				{/if}
			</div>
		{/each}
		<span class="text-xs text-gray-500 pl-3">
			{memberList.length} other{memberList.length !== 1 ? 's' : ''}
		</span>
	</div>
{/if}
