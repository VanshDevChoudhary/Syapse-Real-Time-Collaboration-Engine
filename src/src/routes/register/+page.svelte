<script lang="ts">
	import { register } from '$lib/api';
	import { goto } from '$app/navigation';
	import SynapseLogo from '$lib/components/SynapseLogo.svelte';

	let email = '';
	let username = '';
	let password = '';
	let agreedTerms = false;
	let error = '';
	let loading = false;

	$: passwordStrength = password.length === 0
		? 'none'
		: password.length < 8
			? 'weak'
			: password.length < 12
				? 'fair'
				: 'strong';

	async function handleSubmit() {
		error = '';
		loading = true;
		try {
			await register(email, username, password);
			goto('/');
		} catch (e) {
			error = e instanceof Error ? e.message : 'Registration failed';
		} finally {
			loading = false;
		}
	}
</script>

<div class="relative min-h-screen flex flex-col bg-espresso-900">
	<!-- Header -->
	<header class="w-full border-b border-amber/10 bg-espresso-900/50 backdrop-blur-md sticky top-0 z-50 px-6 py-4">
		<div class="max-w-7xl mx-auto flex items-center justify-between">
			<a href="/">
				<SynapseLogo size={28} />
			</a>
			<a class="text-sm font-semibold text-amber hover:text-amber-hover transition-colors px-4 py-2" href="/login">
				Sign In
			</a>
		</div>
	</header>

	<!-- Main -->
	<main class="flex-1 flex items-center justify-center p-6">
		<div class="w-full max-w-md card p-8 md:p-10 flex flex-col gap-8 animate-slide-up">
			<!-- Header -->
			<div class="flex flex-col gap-2">
				<h2 class="text-3xl font-bold text-espresso-100 tracking-tight">Create Account</h2>
				<p class="text-espresso-400 text-sm">Join the real-time collaboration workspace.</p>
			</div>

			{#if error}
				<div class="px-4 py-3 border border-red-500/30 bg-red-500/10 text-red-400 text-sm rounded">
					{error}
				</div>
			{/if}

			<!-- Form -->
			<form on:submit|preventDefault={handleSubmit} class="flex flex-col gap-5">
				<div class="flex flex-col gap-2">
					<label class="label-text" for="username">Username</label>
					<div class="relative group">
						<svg class="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-espresso-400 group-focus-within:text-amber transition-colors" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"/></svg>
						<input
							id="username"
							type="text"
							bind:value={username}
							required
							class="input-field pl-10"
							placeholder="your_handle"
						/>
					</div>
				</div>

				<div class="flex flex-col gap-2">
					<label class="label-text" for="email">Email Address</label>
					<div class="relative group">
						<svg class="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-espresso-400 group-focus-within:text-amber transition-colors" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z"/></svg>
						<input
							id="email"
							type="email"
							bind:value={email}
							required
							class="input-field pl-10"
							placeholder="you@example.com"
						/>
					</div>
				</div>

				<div class="flex flex-col gap-2">
					<label class="label-text" for="password">Password</label>
					<div class="relative group">
						<svg class="absolute left-3 top-1/2 -translate-y-1/2 w-5 h-5 text-espresso-400 group-focus-within:text-amber transition-colors" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z"/></svg>
						<input
							id="password"
							type="password"
							bind:value={password}
							required
							minlength="8"
							class="input-field pl-10"
							placeholder="••••••••"
						/>
					</div>
					{#if passwordStrength !== 'none'}
						<div class="flex items-center gap-2 mt-1">
							<div class="flex gap-1 flex-1">
								<div class="h-1 flex-1 rounded-full {passwordStrength === 'weak' ? 'bg-red-500' : passwordStrength === 'fair' ? 'bg-amber' : 'bg-green-500'}"></div>
								<div class="h-1 flex-1 rounded-full {passwordStrength === 'fair' ? 'bg-amber' : passwordStrength === 'strong' ? 'bg-green-500' : 'bg-espresso-700'}"></div>
								<div class="h-1 flex-1 rounded-full {passwordStrength === 'strong' ? 'bg-green-500' : 'bg-espresso-700'}"></div>
							</div>
							<span class="text-xs text-espresso-400 capitalize">{passwordStrength}</span>
						</div>
					{:else}
						<p class="text-xs text-espresso-500 mt-1">Minimum 8 characters</p>
					{/if}
				</div>

				<div class="flex items-center gap-3 mt-2">
					<input
						id="terms"
						type="checkbox"
						bind:checked={agreedTerms}
						class="w-4 h-4 rounded border-espresso-700 bg-espresso-900 text-amber focus:ring-amber focus:ring-offset-espresso-900"
					/>
					<label class="text-sm text-espresso-400" for="terms">
						I agree to the <span class="text-espresso-300 hover:text-amber underline cursor-pointer">Terms of Service</span>
					</label>
				</div>

				<button type="submit" disabled={loading || !agreedTerms} class="btn-amber disabled:opacity-50 mt-4">
					{#if loading}
						<svg class="animate-spin w-5 h-5" viewBox="0 0 24 24" fill="none">
							<circle cx="12" cy="12" r="10" stroke="currentColor" stroke-width="3" class="opacity-25"/>
							<path d="M4 12a8 8 0 018-8" stroke="currentColor" stroke-width="3" stroke-linecap="round" class="opacity-75"/>
						</svg>
						Creating account...
					{:else}
						<span>Create My Account</span>
						<svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24"><path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M14 5l7 7m0 0l-7 7m7-7H3"/></svg>
					{/if}
				</button>
			</form>

			<!-- OAuth -->
			<div class="flex flex-col gap-6">
				<div class="relative">
					<div class="absolute inset-0 flex items-center"><div class="w-full border-t border-espresso-700/50"></div></div>
					<div class="relative flex justify-center text-xs uppercase">
						<span class="bg-espresso-800 px-4 text-espresso-500 tracking-widest">Or Register With</span>
					</div>
				</div>
				<div class="grid grid-cols-2 gap-4">
					<button class="btn-outline rounded">
						<svg class="w-4 h-4" viewBox="0 0 24 24"><path d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 01-2.2 3.32v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.1z" fill="#4285F4"/><path d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" fill="#34A853"/><path d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z" fill="#FBBC05"/><path d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" fill="#EA4335"/></svg>
						Google
					</button>
					<button class="btn-outline rounded">
						<svg class="w-4 h-4" fill="currentColor" viewBox="0 0 24 24"><path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/></svg>
						GitHub
					</button>
				</div>
			</div>

			<p class="text-center text-sm text-espresso-400">
				Already have an account?
				<a class="text-amber font-bold hover:underline ml-1" href="/login">Log In</a>
			</p>
		</div>
	</main>

	<!-- Footer -->
	<footer class="p-8 text-center">
		<div class="max-w-7xl mx-auto flex flex-col items-center gap-4">
			<div class="flex gap-6 text-espresso-500 text-xs uppercase tracking-[0.2em] font-medium">
				<span class="hover:text-amber transition-colors cursor-pointer">Privacy</span>
				<span class="hover:text-amber transition-colors cursor-pointer">Terms</span>
				<span class="hover:text-amber transition-colors cursor-pointer">Support</span>
			</div>
			<p class="text-espresso-600/40 text-[10px] uppercase tracking-widest mt-2">Synapse Collaboration Platform</p>
		</div>
	</footer>
</div>
