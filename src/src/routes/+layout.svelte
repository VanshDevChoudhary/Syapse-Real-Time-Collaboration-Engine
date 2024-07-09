<script lang="ts">
	import '../app.css';
	import { auth } from '$lib/stores/auth';
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { browser } from '$app/environment';

	const publicRoutes = ['/login', '/register'];

	$: {
		if (browser && !$auth.user && !publicRoutes.includes($page.url.pathname)) {
			goto('/login');
		}
	}
</script>

<svelte:head>
	<title>Synapse</title>
</svelte:head>

<div class="min-h-screen bg-gray-950 text-gray-100">
	<slot />
</div>
