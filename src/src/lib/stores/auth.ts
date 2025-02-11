import { writable } from 'svelte/store';
import { browser } from '$app/environment';

export interface AuthUser {
	id: string;
	email: string;
	username: string;
	avatar_url?: string;
}

interface AuthState {
	user: AuthUser | null;
	accessToken: string | null;
	refreshToken: string | null;
}

const STORAGE_KEY = 'synapse_auth';

function loadFromStorage(): AuthState {
	if (!browser) return { user: null, accessToken: null, refreshToken: null };
	try {
		const raw = localStorage.getItem(STORAGE_KEY);
		if (raw) return JSON.parse(raw);
	} catch {}
	return { user: null, accessToken: null, refreshToken: null };
}

function saveToStorage(state: AuthState) {
	if (!browser) return;
	if (state.user) {
		localStorage.setItem(STORAGE_KEY, JSON.stringify(state));
	} else {
		localStorage.removeItem(STORAGE_KEY);
	}
}

function createAuthStore() {
	const { subscribe, set, update } = writable<AuthState>(loadFromStorage());

	return {
		subscribe,
		setAuth(user: AuthUser, accessToken: string, refreshToken: string) {
			const state = { user, accessToken, refreshToken };
			saveToStorage(state);
			set(state);
		},
		setTokens(accessToken: string, refreshToken: string) {
			update(s => {
				const next = { ...s, accessToken, refreshToken };
				saveToStorage(next);
				return next;
			});
		},
		clear() {
			const empty = { user: null, accessToken: null, refreshToken: null };
			saveToStorage(empty);
			set(empty);
		},
	};
}

export const auth = createAuthStore();
