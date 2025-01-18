# Technical Requirements Document (TRD)

## 1. Overview

**Project:** Synapse — Real-Time Collaboration Engine
**Date:** March 10, 2026
**Based on PRD Version:** 1.0

### 1.1 Technical Summary

Synapse is a monolithic Go backend serving both REST and WebSocket APIs, paired with a SvelteKit frontend. The system implements three custom distributed systems primitives: a Lamport-clock CRDT for presence state, an operational transform engine for document merging, and a WebRTC signaling layer for P2P presence fallback. ScyllaDB handles persistent storage (optimized for time-series message data), Redis handles ephemeral state and pub/sub, and the entire stack runs in Docker Compose.

---

## 2. System Architecture

### 2.1 Architecture Pattern

Monolith with internal package boundaries. Go backend is a single binary with clean internal package separation (`internal/crdt`, `internal/ot`, `internal/ws`, `internal/api`, etc.). This is intentional — microservices for a portfolio demo adds operational complexity without architectural benefit. The design docs explain how packages map to services if scaling horizontally.

### 2.2 High-Level Architecture

```
┌─────────────────────────────────────────────────────────────┐
│  Browser (SvelteKit)                                         │
│  ┌─────────┐  ┌──────────┐  ┌───────────┐  ┌─────────────┐ │
│  │ Channel  │  │ Document │  │ Presence  │  │  Conflict   │ │
│  │   UI     │  │  Editor  │  │  Display  │  │ Resolution  │ │
│  └────┬─────┘  └────┬─────┘  └─────┬─────┘  └──────┬──────┘ │
│       │              │              │               │        │
│       │    ┌─────────┴──────────────┴───────────────┘        │
│       │    │         WebSocket Client                        │
│       │    │    ┌──────────────────────┐                     │
│       │    │    │  WebRTC Data Channel │ ← P2P presence only │
│       │    │    └──────────────────────┘                     │
│       │    │         IndexedDB (offline queue)               │
└───────┼────┼─────────────────────────────────────────────────┘
        │    │
   HTTP │    │ WS
        │    │
┌───────┴────┴─────────────────────────────────────────────────┐
│  Go Backend (single binary)                                   │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────────┐ │
│  │ REST API │  │ WS Hub   │  │ CRDT     │  │  OT Engine   │ │
│  │ (auth,   │  │ (rooms,  │  │ Presence │  │  (transform, │ │
│  │  CRUD)   │  │  routing)│  │ Merge    │  │   compose)   │ │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └──────┬───────┘ │
│       │              │              │               │        │
│       └──────────────┴──────────────┴───────────────┘        │
│                          │                                    │
│              ┌───────────┴────────────┐                      │
│              │                        │                      │
│         ┌────┴─────┐           ┌──────┴──────┐              │
│         │ ScyllaDB │           │    Redis    │              │
│         │ (persist)│           │ (pub/sub +  │              │
│         │          │           │  presence)  │              │
│         └──────────┘           └─────────────┘              │
└──────────────────────────────────────────────────────────────┘
```

### 2.3 Component Breakdown

| Component | Responsibility | Technology | Notes |
|-----------|---------------|-----------|-------|
| REST API | Auth, CRUD for channels/docs/users | Go net/http | Standard REST, JWT middleware |
| WebSocket Hub | Connection management, room routing, message broadcast | gorilla/websocket | Hub pattern with per-room goroutines |
| CRDT Presence | Merge concurrent presence states | Go (pure functions) | Lamport clocks, merge-not-overwrite |
| OT Engine | Transform offline operations against concurrent ops | Go (pure functions) | Transform table for all op-type pairs |
| WebRTC Signaling | SDP exchange for P2P negotiation | Go (via existing WS) | Reuses WebSocket connection for signaling |
| SvelteKit App | All UI: channels, editor, presence, conflicts | SvelteKit + TS | SSR disabled for app routes, SPA behavior |
| ScyllaDB | Messages, documents, operations, users | ScyllaDB 5.x | Wide-column, time-series partitioning |
| Redis | Presence cache, pub/sub, session store | Redis 7.x | Ephemeral data only, no persistence needed |

---

## 3. Frontend Architecture

### 3.1 Framework & Routing

- **Framework:** SvelteKit with TypeScript, Tailwind CSS
- **SSR:** Disabled for app routes (SPA mode) — real-time apps don't benefit from SSR
- **Auth pages:** SSR enabled for login/register (SEO irrelevant but faster initial load)

**Key Routes:**
- `/` → Landing / redirect to `/channels`
- `/login`, `/register` → Auth pages
- `/channels` → Channel list sidebar + active channel view
- `/channels/[id]` → Channel messages
- `/documents/[id]` → Document editor with collaboration
- `/documents/[id]/conflicts` → Conflict resolution view (or inline)

### 3.2 State Management

- **Svelte stores** for global state (auth, active user, active channel)
- **Per-component state** via standard Svelte `let` declarations and `$:` reactive statements
- **WebSocket store** — singleton writable store managing connection lifecycle, message dispatch, reconnection
- **Presence store** — derived from WebSocket messages, keyed by room/user
- **Document store** — per-document reactive state with operation queue

No external state library. Svelte's built-in reactivity handles this scale.

### 3.3 Key UI Components

| Component | Purpose | Complexity |
|-----------|---------|-----------|
| ChannelSidebar | List channels, create channel, show online status | Simple |
| MessageFeed | Scrollable message list with pagination | Medium |
| MessageInput | Text input with typing indicator broadcast | Simple |
| DocumentEditor | Block-based editor with real-time sync | Complex |
| BlockRenderer | Render individual block by type | Medium |
| PresenceOverlay | Colored cursors, selection highlights, avatars | Complex |
| ConflictDiff | Side-by-side diff with accept/reject | Complex |
| TransportIndicator | Show server-relay vs P2P status | Simple |
| OfflineIndicator | Show offline status and sync progress | Simple |

---

## 4. Backend Architecture

### 4.1 API Design

- **Style:** REST for CRUD, WebSocket for real-time
- **Base URL:** `/api/v1/`
- **Auth:** JWT Bearer token on all authenticated endpoints; WebSocket auth via token in initial handshake query param

### 4.2 Endpoint Summary

| Method | Endpoint | Purpose | Auth |
|--------|----------|---------|------|
| POST | /api/v1/auth/register | Create account | No |
| POST | /api/v1/auth/login | Get JWT tokens | No |
| POST | /api/v1/auth/refresh | Refresh access token | Yes (refresh) |
| GET | /api/v1/channels | List user's channels | Yes |
| POST | /api/v1/channels | Create channel | Yes |
| GET | /api/v1/channels/:id/messages | Get message history | Yes |
| POST | /api/v1/documents | Create document | Yes |
| GET | /api/v1/documents/:id | Get document with blocks | Yes |
| GET | /api/v1/documents/:id/operations | Get operation log | Yes |
| POST | /api/v1/documents/:id/conflicts/:cid/resolve | Resolve conflict | Yes |
| WS | /ws?token=xxx | WebSocket connection | Yes (query) |

### 4.3 WebSocket Message Protocol

All WS messages are JSON with a `type` field:

**Client → Server:**
- `channel:join` / `channel:leave` — join/leave room
- `channel:message` — send message
- `channel:typing` — typing indicator
- `document:join` / `document:leave` — join/leave document room
- `document:operation` — send edit operation
- `presence:update` — presence state update
- `webrtc:offer` / `webrtc:answer` / `webrtc:ice` — WebRTC signaling

**Server → Client:**
- `channel:message` — broadcast message
- `channel:typing` — broadcast typing
- `document:operation` — broadcast operation
- `document:conflict` — notify of conflict
- `presence:state` — merged presence state for room
- `webrtc:offer` / `webrtc:answer` / `webrtc:ice` — relay signaling
- `system:negotiate-p2p` — signal to switch to P2P
- `system:error` — error message

### 4.4 Go Package Structure

```
cmd/
  synapse/
    main.go              — entry point, wire up dependencies

internal/
  api/
    router.go            — HTTP router setup
    middleware.go         — JWT auth, CORS, logging
    auth.go              — register, login, refresh handlers
    channels.go          — channel CRUD handlers
    documents.go         — document CRUD handlers
  ws/
    hub.go               — connection hub, room management
    client.go            — per-client goroutine, read/write pumps
    protocol.go          — message type definitions, serialization
    signaling.go         — WebRTC SDP/ICE relay logic
  crdt/
    presence.go          — presence state type, merge function
    clock.go             — Lamport clock / vector clock implementation
  ot/
    operation.go         — operation type definitions
    transform.go         — transform functions for all op-type pairs
    compose.go           — operation composition
    engine.go            — orchestrator: receive ops, transform, apply
  store/
    scylla.go            — ScyllaDB connection, query helpers
    users.go             — user CRUD
    channels.go          — channel/member CRUD
    messages.go          — message insert/query (time-series)
    documents.go         — document/block/operation CRUD
  auth/
    jwt.go               — token generation, validation, refresh
    hash.go              — bcrypt password hashing
  config/
    config.go            — env var parsing, defaults

pkg/
  types/
    models.go            — shared domain types (User, Channel, Message, etc.)
```

### 4.5 Background Jobs

None in V1. All operations are request-driven. If presence cleanup is needed, a goroutine ticker inside the hub handles stale presence eviction (no external job scheduler).

---

## 5. Database Design

### 5.1 Database Choice & Justification

- **Primary DB:** ScyllaDB — wide-column store. Messages are time-series data (partition by channel, cluster by time). Presence history is append-only. This is the correct data model, and using it demonstrates knowledge beyond "everything is PostgreSQL."
- **Driver:** gocql (Go driver for Cassandra/ScyllaDB)
- **No ORM:** CQL queries written directly. ScyllaDB doesn't benefit from ORMs.

### 5.2 Migration Strategy

CQL schema files in `db/migrations/` numbered sequentially. Applied manually or via init script in Docker entrypoint. No migration framework — ScyllaDB schema changes are additive (add columns, add tables).

---

## 6. Authentication & Authorization

### 6.1 Auth Implementation

- **Custom JWT** — Go `golang-jwt/jwt` library
- **Access token:** 15-minute expiry, contains user_id and username
- **Refresh token:** 7-day expiry, stored hashed in ScyllaDB
- **Password hashing:** bcrypt with cost 12
- **Login flow:** email + password → access token + refresh token

### 6.2 Authorization Model

Simple ownership model for V1:
- Channel creator can delete their channel
- Any channel member can send messages
- Document creator can delete their document
- Any user in the channel can edit documents in that channel
- No role-based permissions beyond owner/member in V1

---

## 7. Third-Party Integrations

| Service | Purpose | Integration | Complexity |
|---------|---------|-------------|-----------|
| Google STUN | WebRTC peer discovery | Browser API (stun:stun.l.google.com:19302) | Simple |

No other third-party services in V1. Everything runs locally.

---

## 8. File Storage & Media

Not in V1. Messages are text-only. Documents are JSON blocks. File sharing is V2.

---

## 9. Error Handling & Logging

- **HTTP errors:** Structured JSON `{ "error": { "code": "...", "message": "..." } }` with appropriate status codes
- **WebSocket errors:** `system:error` message type with error code
- **Go logging:** `slog` structured logger. JSON format in production, text in development.
- **Frontend errors:** Svelte error boundaries on route level. Toast notifications for transient errors.
- **Monitoring:** None in V1. Docker logs + structured logging is sufficient for demo.

---

## 10. Environment & Configuration

| Variable | Purpose | Default |
|----------|---------|---------|
| PORT | HTTP server port | 8080 |
| WS_PORT | WebSocket port (if separate) | Same as PORT |
| SCYLLA_HOSTS | ScyllaDB contact points | localhost:9042 |
| SCYLLA_KEYSPACE | Keyspace name | synapse |
| REDIS_URL | Redis connection | redis://localhost:6379 |
| JWT_SECRET | JWT signing key | (required, no default) |
| JWT_ACCESS_TTL | Access token TTL | 15m |
| JWT_REFRESH_TTL | Refresh token TTL | 168h |
| P2P_THRESHOLD | Connection count to trigger P2P | 50 |
| LOG_LEVEL | Logging level | info |
| LOG_FORMAT | json or text | text |

---

## 11. Security Considerations

- **Input validation:** All API inputs validated with struct tags. WebSocket messages validated against protocol schema.
- **SQL injection:** N/A — ScyllaDB uses parameterized CQL queries via gocql.
- **XSS:** Svelte auto-escapes output. No `{@html}` except in the block editor (sanitized).
- **CORS:** Configured to allow only the SvelteKit dev server origin and production origin.
- **WebSocket auth:** Token validated on connection upgrade. Invalid token = connection refused.
- **Rate limiting:** Not in V1. Add at reverse proxy layer if needed.

---

## 12. Performance Considerations

- **WebSocket fan-out:** Per-room goroutines limit broadcast scope. No global broadcast.
- **Presence debouncing:** Client-side debounce at 50ms for cursor/selection updates. Server doesn't echo back to sender.
- **ScyllaDB partitioning:** Messages partitioned by channel_id with clustering on timeuuid. Reads are single-partition scans.
- **Redis presence:** Presence state in Redis hashes with TTL. Stale entries auto-expire.
- **OT batching:** Multiple offline ops transformed in a single pass, not one at a time.

---

## 13. Technical Risks & Mitigations

| Risk | Impact | Mitigation |
|------|--------|-----------|
| ScyllaDB operational complexity | Setup friction, debugging harder than PostgreSQL | Docker Compose with pre-configured ScyllaDB. Seed script validates connectivity. |
| OT correctness | Incorrect transforms = data corruption | Property-based testing for all op-pair transforms. Design doc with formal transform table. |
| WebRTC browser inconsistencies | P2P may not work in all browsers | Graceful fallback to server relay. Feature detection before negotiation. |
| CRDT convergence failures | Presence states diverge | Fuzz testing with randomized concurrent updates. Periodic full-state sync as safety net. |
| SvelteKit learning curve | Slower frontend development | Svelte docs are excellent. Components are simpler than React equivalents. |
