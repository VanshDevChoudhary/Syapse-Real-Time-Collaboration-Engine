# Synapse

Real-time collaboration engine with custom CRDT presence, offline OT merging, and WebRTC P2P fallback.

Built with Go, SvelteKit, ScyllaDB, Redis, and browser WebRTC APIs.

## Quick Start

```bash
cp .env.example .env
# fill in JWT_SECRET at minimum

docker compose up -d
```

Wait for ScyllaDB to become healthy (~60s on first run), then seed demo data:

```bash
# option A: run seed via docker compose profile
docker compose --profile seed run --rm seed

# option B: run seed against a running ScyllaDB
docker compose exec api go run ./cmd/seed/
```

Open `http://localhost:5173` and log in.

## Demo Credentials

| User  | Email            | Password      |
|-------|------------------|---------------|
| alice | alice@demo.com   | password123   |
| bob   | bob@demo.com     | password123   |

**What's seeded:**

- **#engineering** channel (alice owns, bob joined) — 25 messages about a load test and OT conflict UI
- **#design** channel (bob owns, alice joined) — empty, ready for live demo
- **Architecture Notes** document in #engineering — 6 blocks (heading, paragraphs, code, list)
- 1 **unresolved conflict** on the ScyllaDB paragraph (alice vs bob edits)
- 1 **resolved conflict** on the architecture bullet list (alice accepted bob's version)

## Architecture

Three-layer design: HTTP/WebSocket API → domain engines (OT + CRDT) → persistence (ScyllaDB + Redis).

Messages use TimeUUID for globally-unique, time-sortable ordering without node coordination. Documents are block-based with an append-only operation log and vector clocks for causal tracking. Conflicts surface as explicit markers — no silent last-write-wins.

WebRTC peer connections activate when a channel exceeds the P2P threshold. Below that, everything routes through the server-side WebSocket hub.

See `docs/` for detailed design documents.

## Known Issues / Roadmap

- ScyllaDB migrations run from `docker-entrypoint-initdb.d` — on restart they may try to re-apply (idempotent CQL, but noisy logs)
- No TURN server — WebRTC only works on LAN or networks without symmetric NAT
- Conflict resolution UI needs the two-column diff view (in progress)
- Redis pub/sub for multi-node message routing not wired yet
- TODO: rate limiting on auth endpoints

## License

MIT
