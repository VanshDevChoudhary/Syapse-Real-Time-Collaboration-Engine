<script lang="ts">
	import { login } from '$lib/api';
	import { goto } from '$app/navigation';
	import SynapseLogo from '$lib/components/SynapseLogo.svelte';

	let email = '';
	let password = '';
	let error = '';
	let loading = false;

	async function handleSubmit() {
		error = '';
		loading = true;
		try {
			await login(email, password);
			goto('/');
		} catch (e) {
			error = e instanceof Error ? e.message : 'Login failed';
		} finally {
			loading = false;
		}
	}
</script>

<div class="relative flex min-h-screen w-full flex-col items-center justify-center overflow-hidden bg-espresso-900 p-4">
	<!-- Header -->
	<header class="absolute top-0 left-0 right-0 flex items-center justify-between px-6 py-6 md:px-12">
		<a href="/">
			<SynapseLogo size={28} />
		</a>
		<a class="text-sm font-medium text-espresso-400 hover:text-amber transition-colors" href="/register">
			Create Account
		</a>
	</header>

	<!-- Card -->
	<main class="w-full max-w-[420px] animate-slide-up">
		<div class="card p-8 md:p-10">
			<div class="mb-10 text-center">
				<h1 class="font-serif text-4xl text-espresso-100 mb-2">Enter Synapse</h1>
				<p class="text-espresso-400 text-sm">Please enter your credentials to continue</p>
			</div>

			{#if error}
				<div class="mb-6 px-4 py-3 border border-red-500/30 bg-red-500/10 text-red-400 text-sm rounded">
					{error}
				</div>
			{/if}

			<form on:submit|preventDefault={handleSubmit} class="space-y-6">
				<div class="space-y-2">
					<label class="label-text" for="email">Email Address</label>
					<input
						id="email"
						type="email"
						bind:value={email}
						required
						class="input-field"
						placeholder="name@example.com"
					/>
				</div>

				<div class="space-y-2">
					<div class="flex items-center justify-between">
						<label class="label-text" for="password">Password</label>
						<span class="text-[10px] font-bold uppercase tracking-tight text-amber cursor-pointer hover:underline">Forgot?</span>
					</div>
					<input
						id="password"
						type="password"
						bind:value={password}
						required
						class="input-field"
						placeholder="••••••••"
					/>
				</div>

				<div class="pt-2">
					<button type="submit" disabled={loading} class="btn-primary disabled:opacity-60">
						{#if loading}
							<svg class="animate-spin w-5 h-5" viewBox="0 0 24 24" fill="none">
								<circle cx="12" cy="12" r="10" stroke="currentColor" stroke-width="3" class="opacity-25"/>
								<path d="M4 12a8 8 0 018-8" stroke="currentColor" stroke-width="3" stroke-linecap="round" class="opacity-75"/>
							</svg>
							Authenticating...
						{:else}
							Sign In
						{/if}
					</button>
				</div>
			</form>

			<!-- Divider -->
			<div class="mt-8 flex items-center justify-center gap-4">
				<div class="h-px flex-1 bg-espresso-700"></div>
				<span class="text-[10px] font-bold uppercase tracking-[0.2em] text-espresso-600">OR</span>
				<div class="h-px flex-1 bg-espresso-700"></div>
			</div>

			<!-- OAuth -->
			<div class="mt-8 grid grid-cols-2 gap-4">
				<button class="btn-outline">
					<svg class="w-4 h-4" viewBox="0 0 24 24" fill="currentColor"><path d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 01-2.2 3.32v2.77h3.57c2.08-1.92 3.28-4.74 3.28-8.1z" fill="#4285F4"/><path d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.57-2.77c-.98.66-2.23 1.06-3.71 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84C3.99 20.53 7.7 23 12 23z" fill="#34A853"/><path d="M5.84 14.09c-.22-.66-.35-1.36-.35-2.09s.13-1.43.35-2.09V7.07H2.18C1.43 8.55 1 10.22 1 12s.43 3.45 1.18 4.93l2.85-2.22.81-.62z" fill="#FBBC05"/><path d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15C17.45 2.09 14.97 1 12 1 7.7 1 3.99 3.47 2.18 7.07l3.66 2.84c.87-2.6 3.3-4.53 6.16-4.53z" fill="#EA4335"/></svg>
					Google
				</button>
				<button class="btn-outline">
					<svg class="w-4 h-4" fill="currentColor" viewBox="0 0 24 24"><path d="M12 0c-6.626 0-12 5.373-12 12 0 5.302 3.438 9.8 8.207 11.387.599.111.793-.261.793-.577v-2.234c-3.338.726-4.033-1.416-4.033-1.416-.546-1.387-1.333-1.756-1.333-1.756-1.089-.745.083-.729.083-.729 1.205.084 1.839 1.237 1.839 1.237 1.07 1.834 2.807 1.304 3.492.997.107-.775.418-1.305.762-1.604-2.665-.305-5.467-1.334-5.467-5.931 0-1.311.469-2.381 1.236-3.221-.124-.303-.535-1.524.117-3.176 0 0 1.008-.322 3.301 1.23.957-.266 1.983-.399 3.003-.404 1.02.005 2.047.138 3.006.404 2.291-1.552 3.297-1.23 3.297-1.23.653 1.653.242 2.874.118 3.176.77.84 1.235 1.911 1.235 3.221 0 4.609-2.807 5.624-5.479 5.921.43.372.823 1.102.823 2.222v3.293c0 .319.192.694.801.576 4.765-1.589 8.199-6.086 8.199-11.386 0-6.627-5.373-12-12-12z"/></svg>
					GitHub
				</button>
			</div>
		</div>

		<p class="mt-8 text-center text-xs text-espresso-500">
			Don't have an account?
			<a class="font-bold text-amber hover:underline ml-1" href="/register">Request Access</a>
		</p>
	</main>

	<!-- Footer -->
	<footer class="absolute bottom-6 text-center">
		<p class="text-[10px] font-medium uppercase tracking-[0.3em] text-espresso-700">
			Synapse &mdash; Real-Time Collaboration
		</p>
	</footer>
</div>
