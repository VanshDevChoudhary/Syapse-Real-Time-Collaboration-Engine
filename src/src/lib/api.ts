import { get } from 'svelte/store';
import { auth, type AuthUser } from './stores/auth';

const BASE = '/api/v1';

let refreshing: Promise<boolean> | null = null;

async function refreshTokens(): Promise<boolean> {
	const state = get(auth);
	if (!state.refreshToken) return false;

	try {
		const res = await fetch(`${BASE}/auth/refresh`, {
			method: 'POST',
			headers: { 'Content-Type': 'application/json' },
			body: JSON.stringify({ refresh_token: state.refreshToken }),
		});

		if (!res.ok) {
			auth.clear();
			return false;
		}

		const data = await res.json();
		auth.setAuth(data.user, data.access_token, data.refresh_token);
		return true;
	} catch {
		auth.clear();
		return false;
	}
}

export async function api<T>(path: string, opts: RequestInit = {}): Promise<T> {
	const state = get(auth);
	const headers: Record<string, string> = {
		'Content-Type': 'application/json',
		...(opts.headers as Record<string, string>),
	};

	if (state.accessToken) {
		headers['Authorization'] = `Bearer ${state.accessToken}`;
	}

	let res = await fetch(`${BASE}${path}`, { ...opts, headers });

	// auto-refresh on 401
	if (res.status === 401 && state.refreshToken) {
		if (!refreshing) {
			refreshing = refreshTokens();
		}
		const ok = await refreshing;
		refreshing = null;

		if (ok) {
			const fresh = get(auth);
			headers['Authorization'] = `Bearer ${fresh.accessToken}`;
			res = await fetch(`${BASE}${path}`, { ...opts, headers });
		}
	}

	if (!res.ok) {
		const body = await res.json().catch(() => ({ error: 'request failed' }));
		throw new ApiError(res.status, body.error || 'request failed');
	}

	return res.json();
}

export class ApiError extends Error {
	status: number;
	constructor(status: number, message: string) {
		super(message);
		this.status = status;
	}
}

export async function register(email: string, username: string, password: string) {
	const data = await api<{ user: AuthUser; access_token: string; refresh_token: string }>(
		'/auth/register',
		{ method: 'POST', body: JSON.stringify({ email, username, password }) }
	);
	auth.setAuth(data.user, data.access_token, data.refresh_token);
	return data;
}

export async function login(email: string, password: string) {
	const data = await api<{ user: AuthUser; access_token: string; refresh_token: string }>(
		'/auth/login',
		{ method: 'POST', body: JSON.stringify({ email, password }) }
	);
	auth.setAuth(data.user, data.access_token, data.refresh_token);
	return data;
}
