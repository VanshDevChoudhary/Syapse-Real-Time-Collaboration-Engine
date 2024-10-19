<script lang="ts">
	import '../app.css';
	import { auth } from '$lib/stores/auth';
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { browser } from '$app/environment';
	import { channels } from '$lib/stores/channels';
	import { ws } from '$lib/stores/websocket';
	import ChannelSidebar from '$lib/components/ChannelSidebar.svelte';

	const publicRoutes = ['/login', '/register'];

	$: isPublic = publicRoutes.includes($page.url.pathname);
	$: isChannelRoute = $page.url.pathname.startsWith('/channels');
	$: isDocumentRoute = $page.url.pathname.startsWith('/documents');

	$: {
		if (browser && !$auth.user && !isPublic) {
			goto('/login');
		}
	}

	$: if (browser && $auth.user) {
		ws.connect();
		channels.load();
	}

	$: if (browser && !$auth.user) {
		ws.disconnect();
		channels.reset();
	}
</script>

<svelte:head>
	<title>Synapse</title>
</svelte:head>

<div class="min-h-screen bg-gray-950 text-gray-100">
	{#if $auth.user && (isChannelRoute || isDocumentRoute)}
		<div class="flex h-screen">
			<ChannelSidebar />
			<main class="flex-1 flex flex-col min-w-0">
				<slot />
			</main>
		</div>
	{:else}
		<slot />
	{/if}
</div>
