# synapse

A real-time collaboration engine that implements the hard parts from scratch — custom CRDT presence with vector clocks, offline document merging via operational transforms, and WebRTC P2P fallback. No Yjs, no Automerge, no Firebase. Just the raw algorithms that power tools like Figma and Google Docs, built in Go and SvelteKit.

## The Three Hard Problems

### 1. Custom Presence CRDT

Wall-clock timestamps can't order concurrent events across distributed nodes — clocks drift, networks delay, and there's no way to tell "concurrent" from "sequential." Synapse uses vector clocks to track causality and a merge function that's provably commutative, associative, and idempotent. Concurrent cursor positions merge deterministically; status flags union; typing indicators OR. No silent overwrites.

See [`docs/CRDT_DESIGN.md`](docs/CRDT_DESIGN.md) for the full algorithm with worked examples and convergence proofs.

### 2. Offline Document Merging

Users go offline, make edits, come back. Their operations were made against a stale document version. Synapse uses block-level operational transforms with a 4×4 transform table covering all operation-pair conflicts. The only true conflict (concurrent updates to the same block) surfaces explicitly in the UI — everything else has a deterministic winner.

See [`docs/OFFLINE_SYNC.md`](docs/OFFLINE_SYNC.md) for the transform table, composition rules, and a step-by-step merge walkthrough.

### 3. WebRTC P2P Fallback

When a room exceeds the P2P threshold, the server signals clients to establish direct peer connections via WebRTC data channels. Presence updates route peer-to-peer, reducing server fan-out. If signaling fails or NAT traversal can't punch through, clients fall back to server relay transparently.

## Quick Start

```bash
cp .env.example .env
# set JWT_SECRET to any random string

docker compose up -d
```

Wait ~60s for ScyllaDB to initialize, then seed demo data:

```bash
docker compose --profile seed run --rm seed
```

Open http://localhost:5173 and log in:

| User  | Email            | Password    |
|-------|------------------|-------------|
| alice | alice@demo.com   | password123 |
| bob   | bob@demo.com     | password123 |

The seed creates two channels, a 6-block document with an unresolved conflict, and 25 messages of conversation history.

## Architecture

```
┌───────────────────────────────────────────────────────┐
│  Browser (SvelteKit)                                  │
│  Channel UI · Document Editor · Presence · Conflicts  │
│  WebSocket Client · WebRTC Data Channel · IndexedDB   │
└──────────┬──────────┬─────────────────────────────────┘
      HTTP │          │ WS
┌──────────┴──────────┴─────────────────────────────────┐
│  Go Backend                                           │
│  REST API · WS Hub · CRDT Merge · OT Engine           │
│         ┌───────────┴──────────────┐                  │
│    ScyllaDB (persist)        Redis (ephemeral)        │
└───────────────────────────────────────────────────────┘
```

Three-layer design: HTTP/WebSocket API → domain engines (OT + CRDT) → persistence. Messages use TimeUUID for globally-unique, time-sortable ordering. Documents are block-based with an append-only operation log. Conflicts surface as explicit markers — no silent last-write-wins.

## Key Files

| File | What it does |
|------|-------------|
| `internal/crdt/presence.go` | CRDT merge function — ~30 lines that guarantee convergence |
| `internal/crdt/clock.go` | Lamport and vector clock implementations |
| `internal/ot/transform.go` | OT transform functions for all operation-type pairs |
| `internal/ot/engine.go` | Orchestrator: receive ops, transform against history, detect conflicts |
| `internal/ws/hub.go` | WebSocket hub with room management and presence routing |
| `internal/crdt/presence_test.go` | Fuzz tests: 10,000 random state pairs verify convergence properties |
| `docs/CRDT_DESIGN.md` | Vector clock algorithm, merge spec, correctness proofs |
| `docs/OFFLINE_SYNC.md` | OT design, transform table, offline merge walkthrough |

## Tech Stack

| Layer | Choice | Why |
|-------|--------|-----|
| Backend | Go 1.22 | Fast, small binaries, goroutines map naturally to per-client WebSocket pumps |
| Frontend | SvelteKit + TypeScript | Reactive stores for real-time state, no virtual DOM overhead |
| Messages DB | ScyllaDB | Wide-column store, time-series partitioning — the correct model for chat messages |
| Ephemeral state | Redis | Presence cache with TTL, pub/sub for multi-node routing |
| Real-time | gorilla/websocket | Battle-tested Go WebSocket library |
| P2P | Browser WebRTC APIs | No external TURN for demo, STUN-only via Google's public servers |
| Styling | Tailwind CSS 3 | Utility-first, no custom CSS framework to maintain |
| Containers | Docker Compose | Single command to run the full stack |

## Known Issues / Roadmap

- ScyllaDB migrations run from `docker-entrypoint-initdb.d` — on restart they re-apply (idempotent but noisy logs)
- No TURN server — WebRTC only works on LAN or networks without symmetric NAT
- Conflict resolution needs a proper two-column diff view (current UI is functional but basic)
- Redis pub/sub for multi-node message routing not wired yet (single-node only)
- [ ] Rich text within blocks (V2)
- [ ] File sharing (V2)
- [ ] Full-text search (V2)
- [ ] Character-level OT within blocks for real-time co-typing (V2)

## License

MIT
