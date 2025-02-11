<script lang="ts">
	import '../app.css';
	import { auth } from '$lib/stores/auth';
	import { page } from '$app/stores';
	import { goto } from '$app/navigation';
	import { browser } from '$app/environment';
	import { onDestroy } from 'svelte';
	import { channels } from '$lib/stores/channels';
	import { ws } from '$lib/stores/websocket';
	import { toasts } from '$lib/stores/toast';
	import ChannelSidebar from '$lib/components/ChannelSidebar.svelte';
	import Toast from '$lib/components/Toast.svelte';

	const publicRoutes = ['/', '/login', '/register'];

	let checking = true;

	$: isPublic = publicRoutes.includes($page.url.pathname);
	$: isChannelRoute = $page.url.pathname.startsWith('/channels');
	$: isDocumentRoute = $page.url.pathname.startsWith('/documents');
	$: needsSidebar = $auth.user && (isChannelRoute || isDocumentRoute);

	$: {
		if (browser) {
			checking = false;
			if (!$auth.user && !isPublic) {
				goto('/login');
			}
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

	const unsubError = ws.on('error', (payload: { message: string }) => {
		toasts.show(payload.message || 'Something went wrong');
	});

	onDestroy(unsubError);
</script>

<svelte:head>
	<title>Synapse</title>
</svelte:head>

<div class="min-h-screen bg-espresso-900 text-espresso-200">
	{#if checking}
		<div class="flex items-center justify-center h-screen">
			<div class="flex flex-col items-center gap-4">
				<svg class="w-10 h-10 animate-spin text-amber" viewBox="0 0 24 24" fill="none">
					<circle cx="12" cy="12" r="10" stroke="currentColor" stroke-width="2" class="opacity-20"/>
					<path d="M4 12a8 8 0 018-8" stroke="currentColor" stroke-width="2" stroke-linecap="round" class="opacity-80"/>
				</svg>
				<span class="text-xs uppercase tracking-widest text-espresso-500">Loading</span>
			</div>
		</div>
	{:else if needsSidebar}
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

<Toast />
