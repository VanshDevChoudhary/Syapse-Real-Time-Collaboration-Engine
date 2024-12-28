<script lang="ts">
	import { register } from '$lib/api';
	import { goto } from '$app/navigation';

	let email = '';
	let username = '';
	let password = '';
	let error = '';
	let loading = false;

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

<div class="flex items-center justify-center min-h-screen">
	<div class="w-full max-w-sm p-8">
		<h1 class="text-2xl font-bold mb-6 text-center">Create account</h1>

		{#if error}
			<div class="bg-red-500/10 border border-red-500/30 text-red-400 px-4 py-2 rounded mb-4 text-sm">
				{error}
			</div>
		{/if}

		<form on:submit|preventDefault={handleSubmit} class="space-y-4">
			<div>
				<label for="email" class="block text-sm text-gray-400 mb-1">Email</label>
				<input
					id="email"
					type="email"
					bind:value={email}
					required
					class="w-full px-3 py-2 bg-gray-900 border border-gray-700 rounded text-gray-100 focus:outline-none focus:border-blue-500"
					placeholder="you@example.com"
				/>
			</div>

			<div>
				<label for="username" class="block text-sm text-gray-400 mb-1">Username</label>
				<input
					id="username"
					type="text"
					bind:value={username}
					required
					class="w-full px-3 py-2 bg-gray-900 border border-gray-700 rounded text-gray-100 focus:outline-none focus:border-blue-500"
					placeholder="coolname42"
				/>
			</div>

			<div>
				<label for="password" class="block text-sm text-gray-400 mb-1">Password</label>
				<input
					id="password"
					type="password"
					bind:value={password}
					required
					minlength="8"
					class="w-full px-3 py-2 bg-gray-900 border border-gray-700 rounded text-gray-100 focus:outline-none focus:border-blue-500"
				/>
				<span class="text-xs text-gray-600 mt-1">At least 8 characters</span>
			</div>

			<button
				type="submit"
				disabled={loading}
				class="w-full py-2 bg-blue-600 hover:bg-blue-700 disabled:opacity-50 rounded font-medium transition-colors"
			>
				{loading ? 'Creating account...' : 'Create account'}
			</button>
		</form>

		<p class="mt-4 text-sm text-gray-500 text-center">
			Already have an account? <a href="/login" class="text-blue-400 hover:underline">Sign in</a>
		</p>
	</div>
</div>
