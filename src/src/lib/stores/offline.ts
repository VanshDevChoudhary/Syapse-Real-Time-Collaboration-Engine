import { writable } from 'svelte/store';
import type { DocOp } from './document';

const DB_NAME = 'synapse_offline';
const STORE_NAME = 'pending_ops';
const DB_VERSION = 1;

export const isOnline = writable(true);

function openDB(): Promise<IDBDatabase> {
	return new Promise((resolve, reject) => {
		const req = indexedDB.open(DB_NAME, DB_VERSION);
		req.onupgradeneeded = () => {
			const db = req.result;
			if (!db.objectStoreNames.contains(STORE_NAME)) {
				db.createObjectStore(STORE_NAME, { autoIncrement: true });
			}
		};
		req.onsuccess = () => resolve(req.result);
		req.onerror = () => reject(req.error);
	});
}

export async function queueOp(docID: string, op: DocOp): Promise<void> {
	const db = await openDB();
	const tx = db.transaction(STORE_NAME, 'readwrite');
	tx.objectStore(STORE_NAME).add({ doc_id: docID, op, queued_at: Date.now() });
	return new Promise((resolve, reject) => {
		tx.oncomplete = () => resolve();
		tx.onerror = () => reject(tx.error);
	});
}

export async function drainQueue(): Promise<Array<{ doc_id: string; op: DocOp }>> {
	const db = await openDB();
	const tx = db.transaction(STORE_NAME, 'readwrite');
	const store = tx.objectStore(STORE_NAME);

	return new Promise((resolve, reject) => {
		const req = store.getAll();
		req.onsuccess = () => {
			const items = req.result;
			store.clear();
			tx.oncomplete = () => resolve(items);
		};
		req.onerror = () => reject(req.error);
	});
}

export async function queueSize(): Promise<number> {
	const db = await openDB();
	const tx = db.transaction(STORE_NAME, 'readonly');
	const store = tx.objectStore(STORE_NAME);
	return new Promise((resolve, reject) => {
		const req = store.count();
		req.onsuccess = () => resolve(req.result);
		req.onerror = () => reject(req.error);
	});
}

if (typeof window !== 'undefined') {
	isOnline.set(navigator.onLine);
	window.addEventListener('online', () => isOnline.set(true));
	window.addEventListener('offline', () => isOnline.set(false));
}
