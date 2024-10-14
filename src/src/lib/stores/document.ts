import { writable, get } from 'svelte/store';
import { ws } from './websocket';
import { auth } from './auth';

export interface Block {
	document_id: string;
	block_id: string;
	type: string;
	content: string;
	position: number;
	version: number;
	updated_by: string;
	updated_at: string;
}

export interface ConflictMarker {
	document_id: string;
	conflict_id: string;
	block_id: string;
	version_a: string;
	version_b: string;
	user_a: string;
	user_b: string;
	resolved: boolean;
	resolved_by?: string;
	resolution?: string;
	created_at: string;
}

export interface DocOp {
	id?: string;
	type: 'insert_block' | 'delete_block' | 'update_block' | 'move_block';
	block_id: string;
	after_id?: string;
	content?: { type: string; text: string; meta?: Record<string, unknown> };
	new_position?: number;
	user_id?: string;
	vector_clock?: Record<string, number>;
	server_version: number;
}

interface DocumentState {
	document_id: string;
	title: string;
	version: number;
	blocks: Block[];
	conflicts: ConflictMarker[];
}

interface AckPayload {
	document_id: string;
	op_id: string;
	server_version: number;
}

interface OpBroadcast {
	document_id: string;
	op: DocOp;
}

interface ConflictBroadcast {
	document_id: string;
	conflict: ConflictMarker;
}

function createDocumentStore() {
	const blocks = writable<Block[]>([]);
	const conflicts = writable<ConflictMarker[]>([]);
	const version = writable(0);
	const title = writable('');
	const loading = writable(false);
	const connected = writable(false);

	let currentDoc: string | null = null;
	let pendingOps: DocOp[] = [];
	let unsubState: (() => void) | null = null;
	let unsubOp: (() => void) | null = null;
	let unsubAck: (() => void) | null = null;
	let unsubConflict: (() => void) | null = null;

	function joinDocument(docID: string) {
		if (currentDoc === docID) return;

		leaveDocument();
		currentDoc = docID;
		blocks.set([]);
		conflicts.set([]);
		version.set(0);
		loading.set(true);
		pendingOps = [];

		unsubState = ws.on('document:state', (payload: DocumentState) => {
			if (payload.document_id !== currentDoc) return;
			title.set(payload.title);
			version.set(payload.version);

			const parsedBlocks: Block[] = typeof payload.blocks === 'string'
				? JSON.parse(payload.blocks) : payload.blocks;
			blocks.set(parsedBlocks.sort((a, b) => a.position - b.position));

			const parsedConflicts: ConflictMarker[] = typeof payload.conflicts === 'string'
				? JSON.parse(payload.conflicts) : payload.conflicts;
			conflicts.set(parsedConflicts);

			loading.set(false);
			connected.set(true);
		});

		unsubOp = ws.on('document:operation', (payload: OpBroadcast) => {
			if (payload.document_id !== currentDoc) return;
			applyRemoteOp(payload.op);
		});

		unsubAck = ws.on('document:ack', (payload: AckPayload) => {
			if (payload.document_id !== currentDoc) return;
			version.set(payload.server_version);
			pendingOps = pendingOps.filter(op => op.id !== payload.op_id);
		});

		unsubConflict = ws.on('document:conflict', (payload: ConflictBroadcast) => {
			if (payload.document_id !== currentDoc) return;
			const c = typeof payload.conflict === 'string'
				? JSON.parse(payload.conflict) : payload.conflict;
			conflicts.update(list => [...list, c]);
		});

		ws.send('document:join', { document_id: docID });
	}

	function leaveDocument() {
		if (currentDoc) {
			ws.send('document:leave', { document_id: currentDoc });
		}
		unsubState?.();
		unsubOp?.();
		unsubAck?.();
		unsubConflict?.();
		unsubState = null;
		unsubOp = null;
		unsubAck = null;
		unsubConflict = null;
		currentDoc = null;
		connected.set(false);
		pendingOps = [];
	}

	function sendOp(op: DocOp) {
		if (!currentDoc) return;
		op.server_version = get(version);
		pendingOps.push(op);
		ws.send('document:operation', {
			document_id: currentDoc,
			op,
		});
	}

	function applyRemoteOp(op: DocOp) {
		version.set(op.server_version);

		switch (op.type) {
			case 'insert_block':
				if (!op.content) break;
				blocks.update(list => {
					let pos = 0;
					if (op.after_id) {
						const afterIdx = list.findIndex(b => b.block_id === op.after_id);
						if (afterIdx >= 0) pos = afterIdx + 1;
					}
					const newBlock: Block = {
						document_id: currentDoc!,
						block_id: op.block_id,
						type: op.content!.type,
						content: op.content!.text,
						position: pos,
						version: 1,
						updated_by: op.user_id || '',
						updated_at: new Date().toISOString(),
					};
					const updated = [...list];
					updated.splice(pos, 0, newBlock);
					return updated.map((b, i) => ({ ...b, position: i }));
				});
				break;

			case 'update_block':
				if (!op.content) break;
				blocks.update(list =>
					list.map(b => b.block_id === op.block_id
						? { ...b, type: op.content!.type, content: op.content!.text, version: b.version + 1 }
						: b
					)
				);
				break;

			case 'delete_block':
				if (!op.block_id) break;
				blocks.update(list =>
					list.filter(b => b.block_id !== op.block_id)
						.map((b, i) => ({ ...b, position: i }))
				);
				break;

			case 'move_block':
				blocks.update(list => {
					const idx = list.findIndex(b => b.block_id === op.block_id);
					if (idx < 0) return list;
					const moved = list[idx];
					const without = list.filter((_, i) => i !== idx);
					const targetPos = Math.min(op.new_position ?? 0, without.length);
					without.splice(targetPos, 0, moved);
					return without.map((b, i) => ({ ...b, position: i }));
				});
				break;
		}
	}

	function insertBlock(afterId: string, blockType: string, text: string) {
		const blockId = crypto.randomUUID();
		const op: DocOp = {
			id: blockId,
			type: 'insert_block',
			block_id: blockId,
			after_id: afterId,
			content: { type: blockType, text },
			server_version: get(version),
		};

		// optimistic local apply
		blocks.update(list => {
			let pos = list.length;
			if (afterId) {
				const afterIdx = list.findIndex(b => b.block_id === afterId);
				if (afterIdx >= 0) pos = afterIdx + 1;
			}
			const newBlock: Block = {
				document_id: currentDoc!,
				block_id: blockId,
				type: blockType,
				content: text,
				position: pos,
				version: 1,
				updated_by: get(auth).user?.id || '',
				updated_at: new Date().toISOString(),
			};
			const updated = [...list];
			updated.splice(pos, 0, newBlock);
			return updated.map((b, i) => ({ ...b, position: i }));
		});

		sendOp(op);
		return blockId;
	}

	function updateBlock(blockId: string, blockType: string, text: string) {
		const op: DocOp = {
			type: 'update_block',
			block_id: blockId,
			content: { type: blockType, text },
			server_version: get(version),
		};

		blocks.update(list =>
			list.map(b => b.block_id === blockId
				? { ...b, type: blockType, content: text }
				: b
			)
		);

		sendOp(op);
	}

	function deleteBlock(blockId: string) {
		const op: DocOp = {
			type: 'delete_block',
			block_id: blockId,
			server_version: get(version),
		};

		blocks.update(list =>
			list.filter(b => b.block_id !== blockId)
				.map((b, i) => ({ ...b, position: i }))
		);

		sendOp(op);
	}

	function moveBlock(blockId: string, newPosition: number) {
		const op: DocOp = {
			type: 'move_block',
			block_id: blockId,
			new_position: newPosition,
			server_version: get(version),
		};

		blocks.update(list => {
			const idx = list.findIndex(b => b.block_id === blockId);
			if (idx < 0) return list;
			const moved = list[idx];
			const without = list.filter((_, i) => i !== idx);
			const targetPos = Math.min(newPosition, without.length);
			without.splice(targetPos, 0, moved);
			return without.map((b, i) => ({ ...b, position: i }));
		});

		sendOp(op);
	}

	function resolveConflict(conflictId: string) {
		conflicts.update(list => list.filter(c => c.conflict_id !== conflictId));
	}

	return {
		blocks,
		conflicts,
		version,
		title,
		loading,
		connected,
		joinDocument,
		leaveDocument,
		insertBlock,
		updateBlock,
		deleteBlock,
		moveBlock,
		resolveConflict,
		sendOp,
	};
}

export const documentStore = createDocumentStore();
