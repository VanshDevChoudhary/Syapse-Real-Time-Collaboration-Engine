import { writable } from 'svelte/store';

interface ToastItem {
	id: number;
	message: string;
	type: 'error' | 'info' | 'success';
}

let nextId = 0;
const { subscribe, update } = writable<ToastItem[]>([]);

function dismiss(id: number) {
	update(t => t.filter(item => item.id !== id));
}

function show(message: string, type: 'error' | 'info' | 'success' = 'error') {
	const id = nextId++;
	update(t => [...t, { id, message, type }]);
	setTimeout(() => dismiss(id), 4000);
}

export const toasts = { subscribe, show, dismiss };
