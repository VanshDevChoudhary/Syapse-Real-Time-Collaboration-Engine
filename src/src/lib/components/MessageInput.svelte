<script lang="ts">
	import { messageStore } from '$lib/stores/messages';

	export let channelName: string = '';

	let text = '';
	let inputEl: HTMLInputElement;
	let typingTimeout: ReturnType<typeof setTimeout> | null = null;
	let showEmoji = false;

	const emojiGroups: Record<string, string[]> = {
		'Smileys': ['😀','😂','🥹','😍','🤩','😎','🤔','😴','🥳','😤','🫡','🤝'],
		'Reactions': ['👍','👎','❤️','🔥','💯','✅','⭐','🎉','👀','💀','🫠','🙏'],
		'Objects': ['💻','📱','🔒','🔑','📎','📝','🗂️','⚡','🚀','🧪','🎯','🛠️'],
	};

	function wrapSelection(before: string, after: string) {
		if (!inputEl) return;
		const start = inputEl.selectionStart ?? text.length;
		const end = inputEl.selectionEnd ?? text.length;
		const selected = text.slice(start, end);
		text = text.slice(0, start) + before + selected + after + text.slice(end);

		// restore cursor after the wrapped text
		const newPos = start + before.length + selected.length + after.length;
		requestAnimationFrame(() => {
			inputEl.focus();
			inputEl.setSelectionRange(newPos, newPos);
		});
	}

	function insertEmoji(emoji: string) {
		const pos = inputEl?.selectionStart ?? text.length;
		text = text.slice(0, pos) + emoji + text.slice(pos);
		showEmoji = false;
		requestAnimationFrame(() => inputEl?.focus());
	}

	function handleKeydown(e: KeyboardEvent) {
		if (e.key === 'Enter' && !e.shiftKey) {
			e.preventDefault();
			send();
			return;
		}
		if (e.key === 'Escape') {
			showEmoji = false;
			return;
		}

		messageStore.sendTyping(true);
		if (typingTimeout) clearTimeout(typingTimeout);
		typingTimeout = setTimeout(() => {
			messageStore.sendTyping(false);
		}, 2000);
	}

	function send() {
		if (!text.trim()) return;
		messageStore.sendMessage(text);
		text = '';
		showEmoji = false;
		if (typingTimeout) {
			clearTimeout(typingTimeout);
			typingTimeout = null;
		}
		messageStore.sendTyping(false);
	}
</script>

<footer class="p-4 bg-espresso-900">
	<div class="flex flex-col border border-espresso-400/30 bg-espresso-800 focus-within:border-amber transition-colors">
		<!-- Toolbar -->
		<div class="flex items-center gap-1 px-3 py-2 border-b border-espresso-700/50">
			<button on:click={() => wrapSelection('**', '**')} class="p-1 text-espresso-500 hover:text-amber transition-colors" title="Bold (wrap **text**)">
				<svg class="w-4 h-4" fill="none" stroke="currentColor" stroke-width="2.5" viewBox="0 0 24 24"><path d="M6 4h8a4 4 0 014 4 4 4 0 01-4 4H6z"/><path d="M6 12h9a4 4 0 014 4 4 4 0 01-4 4H6z"/></svg>
			</button>
			<button on:click={() => wrapSelection('*', '*')} class="p-1 text-espresso-500 hover:text-amber transition-colors" title="Italic (wrap *text*)">
				<svg class="w-4 h-4" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M10 4h4m-2 0l-4 16m0 0h4"/></svg>
			</button>
			<button on:click={() => wrapSelection('`', '`')} class="p-1 text-espresso-500 hover:text-amber transition-colors" title="Code (wrap `text`)">
				<svg class="w-4 h-4" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M10 20l4-16m4 4l4 4-4 4M6 16l-4-4 4-4"/></svg>
			</button>
			<div class="w-px h-4 bg-espresso-700 mx-1"></div>
			<button on:click={() => wrapSelection('[', '](url)')} class="p-1 text-espresso-500 hover:text-amber transition-colors" title="Link (wrap [text](url))">
				<svg class="w-4 h-4" fill="none" stroke="currentColor" stroke-width="2" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" d="M13.828 10.172a4 4 0 00-5.656 0l-4 4a4 4 0 105.656 5.656l1.102-1.101m-.758-4.899a4 4 0 005.656 0l4-4a4 4 0 00-5.656-5.656l-1.1 1.1"/></svg>
			</button>
		</div>

		<!-- Input row -->
		<div class="flex items-center px-4 py-3 relative">
			<input
				bind:this={inputEl}
				type="text"
				bind:value={text}
				on:keydown={handleKeydown}
				placeholder="Message #{channelName || 'channel'}"
				class="flex-1 bg-transparent border-none focus:ring-0 focus:outline-none outline-none text-espresso-200 placeholder:text-espresso-600 text-sm"
			/>

			<div class="flex items-center gap-2 ml-3 shrink-0">
				<!-- Emoji picker -->
				<div class="relative">
					<button on:click={() => showEmoji = !showEmoji} class="text-espresso-500 hover:text-amber transition-colors {showEmoji ? 'text-amber' : ''}">
						<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M14.828 14.828a4 4 0 01-5.656 0M9 10h.01M15 10h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"/></svg>
					</button>

					{#if showEmoji}
						<div class="absolute bottom-10 right-0 w-72 bg-espresso-800 border border-espresso-700 shadow-xl z-50 p-3 space-y-3">
							{#each Object.entries(emojiGroups) as [group, emojis]}
								<div>
									<span class="text-[9px] uppercase tracking-widest text-espresso-500 font-bold">{group}</span>
									<div class="grid grid-cols-6 gap-1 mt-1">
										{#each emojis as em}
											<button
												on:click={() => insertEmoji(em)}
												class="w-9 h-9 flex items-center justify-center text-lg hover:bg-espresso-700 rounded transition-colors"
											>{em}</button>
										{/each}
									</div>
								</div>
							{/each}
						</div>
					{/if}
				</div>

				<button
					on:click={send}
					disabled={!text.trim()}
					class="bg-amber text-espresso-900 px-4 py-1.5 text-xs font-bold uppercase tracking-widest hover:bg-amber-hover transition-colors disabled:opacity-30 disabled:cursor-not-allowed"
				>Send</button>
			</div>
		</div>
	</div>
</footer>
