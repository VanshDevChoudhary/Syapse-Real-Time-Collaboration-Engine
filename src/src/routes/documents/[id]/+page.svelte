<script lang="ts">
	import { page } from '$app/stores';
	import { onDestroy, onMount } from 'svelte';
	import { documentStore } from '$lib/stores/document';
	import { presenceStore } from '$lib/stores/presence';
	import { p2p } from '$lib/webrtc/manager';
	import DocumentEditor from '$lib/components/DocumentEditor.svelte';
	import PresenceAvatars from '$lib/components/PresenceAvatars.svelte';
	import TransportIndicator from '$lib/components/TransportIndicator.svelte';
	import OfflineIndicator from '$lib/components/OfflineIndicator.svelte';
	import SynapseLogo from '$lib/components/SynapseLogo.svelte';

	import { toasts } from '$lib/stores/toast';

	const { title, version, loading } = documentStore;

	let activeMenu: string | null = null;

	function toggleMenu(name: string, e: MouseEvent) {
		e.stopPropagation();
		activeMenu = activeMenu === name ? null : name;
	}

	function closeMenu() {
		activeMenu = null;
	}

	function menuAction(label: string) {
		activeMenu = null;
		if (label === 'Export as JSON') {
			const blob = new Blob([JSON.stringify({ title: $title, version: $version }, null, 2)], { type: 'application/json' });
			const url = URL.createObjectURL(blob);
			const a = document.createElement('a');
			a.href = url;
			a.download = ($title || 'document') + '.json';
			a.click();
			URL.revokeObjectURL(url);
			toasts.show('Exported document', 'success');
		} else if (label === 'Copy link') {
			navigator.clipboard.writeText(window.location.href);
			toasts.show('Link copied to clipboard', 'success');
		} else if (label === 'Print') {
			window.print();
		} else if (label === 'Select All') {
			document.execCommand('selectAll');
		} else if (label === 'Fullscreen') {
			if (!document.fullscreenElement) {
				document.documentElement.requestFullscreen();
			} else {
				document.exitFullscreen();
			}
		} else {
			toasts.show(label, 'info');
		}
	}

	function shareDoc() {
		navigator.clipboard.writeText(window.location.href);
		toasts.show('Share link copied', 'success');
	}

	const menus: Record<string, string[]> = {
		File: ['Export as JSON', 'Print', 'Copy link'],
		Edit: ['Select All', 'Undo', 'Redo'],
		View: ['Fullscreen', 'Focus mode', 'Show version history'],
		Insert: ['Paragraph', 'Heading', 'Code block', 'List'],
	};

	$: docId = $page.params.id;

	$: if (docId) {
		documentStore.joinDocument(docId);
		presenceStore.join('doc:' + docId);
		p2p.setRoom('doc:' + docId);
	}

	onMount(() => {
		p2p.init();
	});

	onDestroy(() => {
		documentStore.leaveDocument();
		presenceStore.leave();
		p2p.destroy();
	});
</script>

<svelte:window on:click={closeMenu} />
<div class="flex-1 flex flex-col min-h-0 bg-espresso-900">
	<!-- Document Header -->
	<header class="flex items-center justify-between border-b border-espresso-700 px-6 py-3 bg-espresso-900/80 backdrop-blur-md shrink-0">
		<div class="flex items-center gap-4">
			<a href="/channels">
				<SynapseLogo size={24} showText={true} textClass="text-base font-bold tracking-tight text-espresso-100" />
			</a>
			<div class="hidden md:flex items-center gap-6 ml-6 text-sm font-medium">
				{#each Object.keys(menus) as name}
					<div class="relative">
						<button on:click={(e) => toggleMenu(name, e)} class="transition-colors {activeMenu === name ? 'text-amber' : 'text-espresso-400 hover:text-amber'}">{name}</button>
						{#if activeMenu === name}
							<div class="absolute top-8 left-0 bg-espresso-800 border border-espresso-700 shadow-xl z-50 min-w-[160px] py-1">
								{#each menus[name] as item}
									<button on:click={() => menuAction(item)} class="w-full text-left px-4 py-2 text-sm text-espresso-300 hover:bg-espresso-700 hover:text-amber transition-colors">{item}</button>
								{/each}
							</div>
						{/if}
					</div>
				{/each}
			</div>
		</div>

		<div class="flex items-center gap-3">
			<TransportIndicator />
			<div class="flex h-7 items-center justify-center border border-espresso-700 px-3">
				<span class="text-espresso-400 text-[10px] uppercase tracking-widest font-bold">v{$version}</span>
			</div>

			<div class="h-6 w-px bg-espresso-700 mx-1"></div>

			<button on:click={shareDoc} class="flex items-center justify-center h-8 w-8 bg-espresso-800 text-espresso-300 hover:bg-amber hover:text-espresso-900 transition-colors" title="Share">
				<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8.684 13.342C8.886 12.938 9 12.482 9 12c0-.482-.114-.938-.316-1.342m0 2.684a3 3 0 110-2.684m0 2.684l6.632 3.316m-6.632-6l6.632-3.316m0 0a3 3 0 105.367-2.684 3 3 0 00-5.367 2.684zm0 9.316a3 3 0 105.368 2.684 3 3 0 00-5.368-2.684z"/></svg>
			</button>
			<button on:click={() => menuAction('Document options')} class="flex items-center justify-center h-8 w-8 bg-espresso-800 text-espresso-300 hover:bg-amber hover:text-espresso-900 transition-colors">
				<svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 5v.01M12 12v.01M12 19v.01M12 6a1 1 0 110-2 1 1 0 010 2zm0 7a1 1 0 110-2 1 1 0 010 2zm0 7a1 1 0 110-2 1 1 0 010 2z"/></svg>
			</button>

			<OfflineIndicator />
		</div>
	</header>

	{#if $loading}
		<div class="flex-1 overflow-y-auto px-6 py-12 md:py-24">
			<div class="max-w-[820px] mx-auto space-y-6">
				<!-- Breadcrumb skeleton -->
				<div class="flex gap-2 mb-12">
					<div class="h-3 w-16 bg-espresso-800 animate-pulse"></div>
					<div class="h-3 w-3 bg-espresso-800/50 animate-pulse"></div>
					<div class="h-3 w-24 bg-espresso-800 animate-pulse"></div>
				</div>
				<!-- Title skeleton -->
				<div class="h-12 bg-espresso-800 animate-pulse w-3/5 mb-4"></div>
				<!-- Avatars skeleton -->
				<div class="flex gap-2 py-4 border-y border-espresso-700/50">
					<div class="w-8 h-8 rounded-full bg-espresso-800 animate-pulse"></div>
					<div class="w-8 h-8 rounded-full bg-espresso-800 animate-pulse -ml-2"></div>
					<div class="h-3 w-28 bg-espresso-800/50 animate-pulse mt-2.5 ml-2"></div>
				</div>
				<!-- Content skeletons -->
				{#each [0, 1, 2, 3] as i (i)}
					<div class="space-y-2.5">
						<div class="h-4 bg-espresso-800/70 animate-pulse" style="width: {55 + Math.random() * 40}%"></div>
						<div class="h-4 bg-espresso-800/50 animate-pulse" style="width: {35 + Math.random() * 55}%"></div>
					</div>
				{/each}
				<!-- Code block skeleton -->
				<div class="h-32 bg-espresso-950 border border-espresso-700 animate-pulse"></div>
				<div class="space-y-2.5">
					<div class="h-4 bg-espresso-800/70 animate-pulse w-3/4"></div>
					<div class="h-4 bg-espresso-800/50 animate-pulse w-1/2"></div>
				</div>
			</div>
		</div>
	{:else}
		<div class="flex-1 overflow-y-auto">
			<!-- Doc title + presence bar -->
			<div class="max-w-[820px] mx-auto px-6 pt-12 md:pt-24">
				<!-- Breadcrumb -->
				<nav class="flex items-center gap-2 mb-12 text-sm text-espresso-500">
					<a class="hover:text-amber transition-colors" href="/channels">Documents</a>
					<svg class="w-3 h-3" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7"/></svg>
					<span class="text-espresso-200">{$title || 'Untitled'}</span>
				</nav>

				<!-- Title -->
				<h1 class="text-espresso-100 font-serif text-4xl md:text-5xl font-bold leading-tight tracking-tight mb-6">
					{$title || 'Untitled Document'}
				</h1>

				<!-- Presence bar -->
				<div class="flex items-center gap-4 py-4 border-y border-espresso-700/50 mb-8">
					<PresenceAvatars />
				</div>
			</div>

			<DocumentEditor />

			<!-- Footer -->
			<div class="max-w-[820px] mx-auto px-6 mt-20 pb-12 pt-8 border-t border-espresso-700 flex justify-between items-center text-[10px] text-espresso-500 uppercase tracking-widest">
				<div class="flex gap-8">
					<span>Last sync: just now</span>
					<span>Version: {$version}</span>
				</div>
				<div class="flex gap-4">
					<span class="hover:text-amber transition-colors cursor-pointer">Privacy</span>
					<span class="hover:text-amber transition-colors cursor-pointer">Protocol Specs</span>
				</div>
			</div>
		</div>
	{/if}

	<!-- Status bar -->
	<footer class="h-8 border-t border-espresso-700 bg-espresso-800 flex items-center justify-between px-6 shrink-0">
		<div class="flex items-center gap-4 text-[10px] text-espresso-500 font-mono">
			<span class="flex items-center gap-1.5">
				<span class="w-1.5 h-1.5 rounded-full bg-green-500"></span>
				SYNCED
			</span>
			<span>UTF-8</span>
		</div>
		<div class="text-[10px] text-espresso-500 font-mono">
			v{$version}
		</div>
	</footer>
</div>
