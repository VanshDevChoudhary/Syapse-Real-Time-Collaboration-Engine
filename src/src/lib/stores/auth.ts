import { writable } from 'svelte/store';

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

function createAuthStore() {
	const { subscribe, set, update } = writable<AuthState>({
		user: null,
		accessToken: null,
		refreshToken: null,
	});

	return {
		subscribe,
		setAuth(user: AuthUser, accessToken: string, refreshToken: string) {
			set({ user, accessToken, refreshToken });
		},
		setTokens(accessToken: string, refreshToken: string) {
			update(s => ({ ...s, accessToken, refreshToken }));
		},
		clear() {
			set({ user: null, accessToken: null, refreshToken: null });
		},
	};
}

export const auth = createAuthStore();
