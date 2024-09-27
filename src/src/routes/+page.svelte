<script lang="ts">
	import { browser } from '$app/environment';
	import { goto } from '$app/navigation';
	import { auth } from '$lib/stores/auth';

	$: if (browser && $auth.user) {
		goto('/channels');
	}
</script>

<div class="flex items-center justify-center h-screen">
	<h1 class="text-4xl font-bold">Synapse</h1>
</div>
