<div align="center">

# S Y N A P S E

**Real-time collaboration engine built from first principles.**

Chat · Documents · CRDT Sync · Offline Merge · WebRTC P2P

![Go](https://img.shields.io/badge/Go-1.22-00ADD8?style=flat-square&logo=go&logoColor=white)
![SvelteKit](https://img.shields.io/badge/SvelteKit-2.5-FF3E00?style=flat-square&logo=svelte&logoColor=white)
![ScyllaDB](https://img.shields.io/badge/ScyllaDB-6.0-6CD5A5?style=flat-square)
![Redis](https://img.shields.io/badge/Redis-7.2-DC382D?style=flat-square&logo=redis&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=flat-square&logo=docker&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-yellow?style=flat-square)

</div>

<br>

<div align="center">
<img src="Screenshots/landing%20page.png" width="100%" alt="Synapse — Landing Page" />
</div>

<br>

No Yjs. No Automerge. No Firebase. Synapse implements the distributed systems primitives that power tools like Figma and Google Docs — vector clocks for causal ordering, operational transforms for offline merge, WebRTC data channels for P2P fallback — all from scratch in Go and SvelteKit.

This isn't a wrapper around existing collaboration libraries. It's the algorithms themselves, built to understand how they actually work.

---

## Under the Hood

Three distributed systems problems that most collaboration tools solve by reaching for a library. Synapse solves them from scratch.

### 1. Presence — Custom CRDT with Vector Clocks

Wall-clock timestamps can't order concurrent events across distributed nodes. Clocks drift, networks delay, and there's no way to tell "concurrent" from "sequential." Synapse tracks causality with vector clocks and merges state through a function that's provably **commutative**, **associative**, and **idempotent**. Concurrent cursor positions merge deterministically — no silent overwrites, no conflicting views between clients.

The merge logic is ~30 lines of Go. The correctness guarantees come from the math, not the volume of code.

<div align="center">
<img src="Screenshots/chat%20interface%20without%20typing%20indicator.png" width="100%" alt="Real-time chat — two clients synced" />
<br>
<sup>Two clients in the same channel. Messages, member presence, and typing indicators sync in real time through vector-clock-ordered CRDT merge.</sup>
</div>

<br>

> **Deep dive:** [`docs/CRDT_DESIGN.md`](docs/CRDT_DESIGN.md) — full algorithm with worked examples, Lamport vs. vector clock comparison, and convergence proofs.

### 2. Documents — Offline-First with Operational Transforms

Users go offline, make edits, reconnect. Their operations were made against a stale document version. Synapse uses block-level operational transforms with a 4x4 transform table covering every operation-pair combination (`insert`, `delete`, `update`, `move`).

Most conflicts resolve automatically with deterministic rules — delete wins over update (you don't want a deleted block reappearing with new text), insert ties break by user ID for stable ordering. The only true conflict — concurrent updates to the same block — surfaces explicitly in the UI with a side-by-side diff. No silent last-write-wins.

<div align="center">
<img src="Screenshots/engineering%20doc.png" width="100%" alt="Document editor with conflict resolution" />
<br>
<sup>Block editor with version tracking. When concurrent edits hit the same block, the UI surfaces both versions (local vs. remote) for manual resolution.</sup>
</div>

<br>

> **Deep dive:** [`docs/OFFLINE_SYNC.md`](docs/OFFLINE_SYNC.md) — OT transform table, composition rules, why OT over CRDT for document structure, and a step-by-step merge walkthrough.

### 3. Transport — WebRTC P2P with Server Fallback

When enough users are in a room, the server signals clients to establish direct peer connections via WebRTC data channels. Presence updates route peer-to-peer, cutting server fan-out. If NAT traversal fails, clients fall back to server relay transparently — no user action required.

---

## Getting Started

```bash
git clone https://github.com/shivang-goliyan/synapse.git
cd synapse
cp .env.example .env       # set JWT_SECRET to any random string
docker compose up -d
```

Wait ~60s for ScyllaDB to initialize, then seed some demo data:

```bash
docker compose --profile seed run --rm seed
```

<div align="center">
<img src="Screenshots/dashboard.png" width="100%" alt="Workspace dashboard" />
<br>
<sup>The workspace view after login — channel sidebar, join or create channels, network status indicator.</sup>
</div>

<br>

Log in with a demo account and start collaborating:

| User | Email | Password |
|------|-------|----------|
| alice | alice@demo.com | password123 |
| bob | bob@demo.com | password123 |

The seed creates two channels, a multi-block document with an unresolved conflict, and a conversation history — enough to see every feature in action.

---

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

Three-layer design: **API** (HTTP + WebSocket) → **Domain engines** (OT transforms + CRDT merge) → **Persistence** (ScyllaDB for durable state, Redis for ephemeral presence and pub/sub routing).

Messages use TimeUUID for globally-unique, time-sortable ordering. Documents are block-based with an append-only operation log. Conflicts are explicit markers in the document — they never resolve silently.

---

## Tech Stack

| Layer | Choice | Reasoning |
|-------|--------|-----------|
| Backend | Go 1.22 | Goroutines map 1:1 to WebSocket client pumps. Low memory per connection. |
| Frontend | SvelteKit + TypeScript | Reactive stores for real-time state without virtual DOM overhead. |
| Message storage | ScyllaDB | Wide-column, time-series partitioned. The correct data model for chat. |
| Ephemeral state | Redis | Presence TTL, pub/sub for multi-node message routing. |
| Real-time | gorilla/websocket | Battle-tested, no framework magic. |
| P2P | Browser WebRTC APIs | STUN-only for demo — no external TURN server. |
| Styling | Tailwind CSS 3 | Utility-first. Dark theme with amber accents. |
| Infra | Docker Compose | Full stack in one command. |

---

## Key Files

| File | Purpose |
|------|---------|
| `internal/crdt/presence.go` | The CRDT merge function — ~30 lines that guarantee convergence |
| `internal/crdt/clock.go` | Lamport and vector clock implementations |
| `internal/ot/transform.go` | OT transform functions for all 16 operation-pair combinations |
| `internal/ot/engine.go` | Receives ops, transforms against history, surfaces conflicts |
| `internal/ws/hub.go` | WebSocket hub — room management, presence routing, client lifecycle |
| `internal/crdt/presence_test.go` | Fuzz tests: 10,000 random state pairs verify convergence properties |
| `docs/CRDT_DESIGN.md` | Vector clock algorithm, merge spec, correctness proofs |
| `docs/OFFLINE_SYNC.md` | OT design, transform table, offline merge walkthrough |

---

## Known Issues / Roadmap

**Current limitations:**
- ScyllaDB migrations run from `docker-entrypoint-initdb.d` — idempotent but noisy on restart
- No TURN server — WebRTC P2P only works on LAN or networks without symmetric NAT
- Redis pub/sub for multi-node message routing is designed but not wired (single-node only for now)

**Planned:**
- [ ] Rich text formatting within blocks
- [ ] File attachments and media sharing
- [ ] Full-text message search
- [ ] Character-level OT for real-time co-typing within blocks
- [ ] E2E encryption for channels

---

## License

MIT — see [`LICENSE`](LICENSE) for details.
