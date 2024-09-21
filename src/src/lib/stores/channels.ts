import { writable } from 'svelte/store';
import { api } from '../api';

export interface Channel {
	id: string;
	name: string;
	description?: string;
	created_by: string;
	created_at: string;
	updated_at: string;
}

function createChannelStore() {
	const { subscribe, set, update } = writable<Channel[]>([]);
	let loaded = false;

	return {
		subscribe,
		async load() {
			if (loaded) return;
			const channels = await api<Channel[]>('/channels');
			set(channels);
			loaded = true;
		},
		async create(name: string, description: string = ''): Promise<Channel> {
			const ch = await api<Channel>('/channels', {
				method: 'POST',
				body: JSON.stringify({ name, description }),
			});
			update(list => [...list, ch]);
			return ch;
		},
		async join(channelId: string) {
			await api(`/channels/${channelId}/join`, { method: 'POST' });
			// reload the list to pick up the new channel
			loaded = false;
			const channels = await api<Channel[]>('/channels');
			set(channels);
			loaded = true;
		},
		reset() {
			set([]);
			loaded = false;
		},
	};
}

export const channels = createChannelStore();
