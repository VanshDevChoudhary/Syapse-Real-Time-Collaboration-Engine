# Build Order — Implementation Plan

## Project: Synapse — Real-Time Collaboration Engine
## Date: March 10, 2026
## Estimated Total Time: ~120-160 hours

---

## Philosophy

Build the hard things first. The three core differentiators (CRDT, OT, WebRTC) are built and tested BEFORE the UI that wraps them. Each phase produces something testable — either via unit tests or a visible checkpoint.

---

## Phase 0: Project Scaffolding [~6 hours]

**Goal:** Repo initialized, Go backend compiles, SvelteKit dev server runs, Docker Compose brings up all services, CI pipeline green.

- [ ] Initialize git repo, create directory structure per TRD package layout
- [ ] Go module init, install dependencies (gorilla/websocket, gocql, go-redis, golang-jwt/jwt)
- [ ] SvelteKit project init with TypeScript + Tailwind CSS
- [ ] Create `docker-compose.yml` with ScyllaDB, Redis, Go backend, SvelteKit
- [ ] Run CQL migration script (001_initial.cql) on ScyllaDB container startup
- [ ] Create `.env.example` with all variables documented
- [ ] Basic Go HTTP server that returns `{"status": "ok"}` on `/health`
- [ ] SvelteKit proxies `/api` to Go backend in dev mode
- [ ] GitHub Actions CI: `go build`, `go vet`, SvelteKit build, lint
- [ ] Create LICENSE (MIT), initial README
- [ ] Create CLAUDE.md (project rules for Claude Code — kept OUTSIDE the repo, reference only)

**Checkpoint:** `docker compose up` brings up all services. `curl localhost:8080/health` returns OK. SvelteKit loads at `localhost:5173`. CI passes.

---

## Phase 1: Auth + User System [~8 hours]

**Goal:** Users can register, login, and get JWT tokens. WebSocket connections are authenticated.

**Depends on:** Phase 0

- [ ] Implement `internal/auth/hash.go` — bcrypt hash/verify
- [ ] Implement `internal/auth/jwt.go` — generate/validate access + refresh tokens
- [ ] Implement `internal/store/users.go` — user CRUD in ScyllaDB (users + users_by_email tables)
- [ ] Implement `internal/store/scylla.go` — ScyllaDB connection pool, session management
- [ ] Implement `internal/api/auth.go` — register, login, refresh handlers
- [ ] Implement `internal/api/middleware.go` — JWT auth middleware, CORS
- [ ] Implement `internal/api/router.go` — HTTP router with middleware chain
- [ ] Implement `internal/store/refresh_tokens.go` — refresh token storage with TTL
- [ ] SvelteKit: login page, register page, auth store (token management)
- [ ] SvelteKit: authenticated fetch wrapper that auto-refreshes tokens

**Checkpoint:** Can register via API, login, receive tokens, access protected endpoint. SvelteKit login flow works end-to-end.

---

## Phase 2: CRDT Presence Engine [~20 hours]

**Goal:** The core CRDT presence merge algorithm is implemented, tested, and documented. This is a showcase phase — the code and docs here are what reviewers look at first.

**Depends on:** Phase 0 (doesn't need auth for unit testing)

- [ ] Implement `internal/crdt/clock.go` — Lamport clock: increment, compare, merge
- [ ] Implement `internal/crdt/clock.go` — Vector clock: increment, compare, merge, happened-before check
- [ ] Implement `internal/crdt/presence.go` — PresenceState struct (cursor, selection, status, typing, clock)
- [ ] Implement `internal/crdt/presence.go` — Merge function: merge two concurrent PresenceStates
- [ ] Implement merge rules: cursor = latest clock, selection = latest clock, status = union, typing = OR within window
- [ ] Write table-driven unit tests for all merge scenarios (same clock, concurrent, happened-before)
- [ ] Write fuzz tests: generate random concurrent PresenceState pairs, verify merge is commutative and convergent
- [ ] Verify: merge(A, B) == merge(B, A) for all fuzzed inputs (commutativity)
- [ ] Verify: merge(merge(A, B), C) == merge(A, merge(B, C)) for all fuzzed inputs (associativity)
- [ ] Write `docs/CRDT_DESIGN.md`:
  - Problem: why last-write-wins fails for presence
  - Lamport clocks: definition, increment rule, ordering
  - Vector clocks: extension to track causality
  - Merge function: specification with pseudocode
  - Worked examples: 3 scenarios (concurrent cursors, concurrent typing, stale update)
  - Correctness argument: why convergence is guaranteed
  - Reference to implementation files

**Checkpoint:** `go test ./internal/crdt/... -count=1 -v` all green. Fuzz tests pass 10,000 iterations. `docs/CRDT_DESIGN.md` is complete and readable.

---

## Phase 3: OT Engine [~25 hours]

**Goal:** Operational transform engine can transform all operation types against each other, handle offline operation queues, and detect conflicts. Fully tested and documented.

**Depends on:** Phase 0

- [ ] Define operation types in `internal/ot/operation.go`:
  - InsertBlock(after_block_id, block)
  - DeleteBlock(block_id)
  - UpdateBlock(block_id, new_content)
  - MoveBlock(block_id, new_position)
- [ ] Implement `internal/ot/transform.go` — transform function for each operation pair:
  - transform(InsertBlock, InsertBlock)
  - transform(InsertBlock, DeleteBlock)
  - transform(InsertBlock, UpdateBlock)
  - transform(InsertBlock, MoveBlock)
  - transform(DeleteBlock, DeleteBlock)
  - transform(DeleteBlock, UpdateBlock)
  - transform(DeleteBlock, MoveBlock)
  - transform(UpdateBlock, UpdateBlock) — conflict detection here
  - transform(UpdateBlock, MoveBlock)
  - transform(MoveBlock, MoveBlock)
- [ ] Implement `internal/ot/compose.go` — compose two operations into one
- [ ] Implement `internal/ot/engine.go` — orchestrator:
  - Accept incoming operations with vector clock
  - Determine if operation is concurrent with server state
  - Transform against all intervening operations
  - Apply to document state
  - Detect and create conflict markers for un-auto-resolvable conflicts
- [ ] Property-based tests: for all op pairs, verify TP1 (transformation property 1):
  - apply(op1) then apply(transform(op2, op1)) == apply(op2) then apply(transform(op1, op2))
- [ ] Test offline scenario: queue N ops, simulate M concurrent server ops, verify merge correctness
- [ ] Write `docs/OFFLINE_SYNC.md`:
  - Problem: offline edits diverge from server state
  - Operation types and their semantics
  - Transform table: what happens for each op-pair combination
  - Conflict detection: when auto-resolve fails
  - Resolution strategy: surface to UI
  - Worked example: user goes offline, makes 3 edits, 2 concurrent server edits, merge result
  - Edge cases: delete-update conflict, move-delete conflict, concurrent inserts at same position

**Checkpoint:** `go test ./internal/ot/... -count=1 -v` all green. Property tests pass for all 10 op-pair combinations. `docs/OFFLINE_SYNC.md` complete.

---

## Phase 4: WebSocket Hub + Messaging [~15 hours]

**Goal:** Real-time messaging works. Users can connect via WebSocket, join channels, send/receive messages.

**Depends on:** Phase 1 (auth), Phase 0 (ScyllaDB)

- [ ] Implement `internal/ws/protocol.go` — message type definitions, JSON serialization
- [ ] Implement `internal/ws/client.go` — per-client struct with read pump and write pump goroutines
- [ ] Implement `internal/ws/hub.go` — central hub: register/unregister clients, room management
- [ ] Room routing: clients join/leave rooms (channel rooms and document rooms)
- [ ] Message broadcasting: messages sent to a channel room go to all clients in that room (except sender)
- [ ] Implement `internal/store/channels.go` — channel CRUD, channel_members, channels_by_user
- [ ] Implement `internal/store/messages.go` — message insert (with timeuuid), paginated reads
- [ ] Implement `internal/api/channels.go` — REST endpoints for channel CRUD, member management
- [ ] WebSocket handler: upgrade HTTP to WS with token validation
- [ ] Integrate Redis pub/sub for presence updates (prepare for multi-node, even though V1 is single-node)
- [ ] SvelteKit: WebSocket client store with reconnection logic
- [ ] SvelteKit: ChannelSidebar component
- [ ] SvelteKit: MessageFeed component with pagination
- [ ] SvelteKit: MessageInput with typing indicator

**Checkpoint:** Two browser tabs can send and receive messages in real-time. Messages persist after server restart. Typing indicators work.

---

## Phase 5: Document Editor + Real-Time Collaboration [~20 hours]

**Goal:** Block-based document editor with real-time collaborative editing. OT engine integrated with WebSocket pipeline.

**Depends on:** Phase 3 (OT engine), Phase 4 (WebSocket hub)

- [ ] Implement `internal/store/documents.go` — document CRUD, block CRUD, operation log CRUD
- [ ] Implement `internal/api/documents.go` — REST endpoints for documents
- [ ] Integrate OT engine into WebSocket hub:
  - Client sends `document:operation` → hub routes to OT engine
  - OT engine transforms against concurrent ops → applies to DB → broadcasts transformed op
- [ ] Implement conflict marker creation and storage when OT detects un-resolvable conflicts
- [ ] Implement conflict resolution endpoint (REST)
- [ ] SvelteKit: DocumentEditor component (block-based)
- [ ] SvelteKit: BlockRenderer for each block type (paragraph, heading, list, code)
- [ ] SvelteKit: Real-time operation dispatching and receiving
- [ ] SvelteKit: Conflict resolution component (side-by-side diff, accept/reject)
- [ ] SvelteKit: Offline queue in IndexedDB — detect offline, queue ops, replay on reconnect
- [ ] Integration test: two users edit same document, verify OT merge

**Checkpoint:** Two users can collaboratively edit a document in real-time. Going offline, editing, and coming back online triggers OT merge. Conflicts on the same block show the conflict resolution UI.

---

## Phase 6: Presence UI + CRDT Integration [~12 hours]

**Goal:** Presence CRDT is integrated end-to-end. Users see colored cursors, selection highlights, and typing indicators driven by the CRDT merge engine.

**Depends on:** Phase 2 (CRDT engine), Phase 5 (document editor)

- [ ] Wire CRDT presence merge into WebSocket hub:
  - Client sends `presence:update` → hub merges via CRDT → broadcasts merged state
- [ ] Redis presence cache: store latest merged presence per room with TTL
- [ ] SvelteKit: Presence store — receives merged presence broadcasts, updates reactive state
- [ ] SvelteKit: PresenceOverlay component — renders cursors, selections, avatars on document
- [ ] SvelteKit: Typing indicators in channel view (driven by presence store)
- [ ] SvelteKit: Online/offline status in channel member list
- [ ] Client-side presence debouncing (50ms for cursor/selection)
- [ ] Stale presence eviction: hub goroutine cleans up presence older than 30s without heartbeat

**Checkpoint:** Two users editing a document see each other's colored cursors and selections in real-time. Typing indicators visible in channels. Closing a tab removes that user's presence within 30s.

---

## Phase 7: WebRTC P2P Fallback [~15 hours]

**Goal:** When server detects high connection load, clients negotiate WebRTC data channels for P2P presence. Graceful fallback on failure.

**Depends on:** Phase 6 (presence working via server)

- [ ] Implement `internal/ws/signaling.go` — relay WebRTC SDP offers/answers/ICE via existing WS
- [ ] Server-side load detection: connection counter per room, threshold check
- [ ] When threshold exceeded: broadcast `system:negotiate-p2p` to all clients in room with peer list
- [ ] SvelteKit: WebRTC manager:
  - Receive negotiate-p2p signal
  - Create RTCPeerConnection with Google STUN
  - Create data channel for presence
  - Exchange SDP via WebSocket signaling
  - On data channel open: route presence updates to data channel instead of WebSocket
- [ ] SvelteKit: TransportIndicator component — shows "Server" or "P2P" connection mode
- [ ] Fallback logic: if data channel closes or ICE fails, seamlessly revert to server relay
- [ ] Document operations NEVER go through P2P — enforce this in the routing logic
- [ ] SvelteKit: OfflineIndicator — show connection status and sync state
- [ ] Test: artificially lower P2P threshold to 2, open 3 tabs, verify P2P negotiation
- [ ] Test: kill WebRTC connection, verify seamless fallback

**Checkpoint:** Opening enough tabs triggers P2P negotiation (visible in transport indicator). Presence works via P2P. Killing the data channel falls back to server relay. Documents always go through server.

---

## Phase 8: Seed Data + Demo Scenarios [~5 hours]

**Goal:** Project has compelling demo data that showcases all three hard problems.

**Depends on:** Phases 5, 6, 7

- [ ] Go seed script (`cmd/seed/main.go`):
  - Create demo users (alice, bob)
  - Create demo channels ("engineering", "design")
  - Create demo document with mixed block types
  - Create pre-existing conflict markers for demo
  - Insert message history for realistic feel
- [ ] Seed scenario 1: Two users edited the same paragraph offline → conflict visible on load
- [ ] Seed scenario 2: Document with resolved and unresolved conflicts showing history
- [ ] Seed scenario 3: Active channel with message history and typing indicators

**Checkpoint:** `docker compose up` + `go run cmd/seed/main.go` produces a demo-ready environment. All three hard problems are demonstrable.

---

## Phase 9: Polish + CI + README [~8 hours]

**Goal:** Production-quality presentation. README is compelling. CI is green. No rough edges in demo flow.

**Depends on:** All previous phases

- [ ] Error handling audit: verify all API endpoints return proper error codes
- [ ] Loading states in SvelteKit (skeleton loaders for messages, documents)
- [ ] Empty states (no channels, no messages, no documents)
- [ ] README.md:
  - Project description (what + why)
  - Architecture diagram
  - Quick start (`docker compose up`)
  - The three hard problems explained briefly with links to design docs
  - Key files for reviewers
  - Tech stack with reasoning
  - Known Issues / Roadmap
  - License
- [ ] CI finalization: go test, vitest, go vet, eslint, build checks
- [ ] Docker Compose health checks for all services
- [ ] Final pass on `docs/CRDT_DESIGN.md` and `docs/OFFLINE_SYNC.md`
- [ ] Screenshot / GIF for README showing collaborative editing

**Checkpoint:** `git clone` → `docker compose up` → demo works. README is compelling. CI is green. Design docs are polished.

---

## Dependency Graph

```
Phase 0 (Scaffolding)
  ├→ Phase 1 (Auth)
  │    └→ Phase 4 (WebSocket + Messaging)
  │         └→ Phase 5 (Document Editor + OT Integration)
  │              ├→ Phase 6 (Presence UI + CRDT Integration)
  │              │    └→ Phase 7 (WebRTC P2P)
  │              │         └→ Phase 8 (Seed Data)
  │              │              └→ Phase 9 (Polish)
  │              └→ Phase 8 (also depends on Phase 5)
  ├→ Phase 2 (CRDT Engine) ← can build in parallel with Phase 1
  └→ Phase 3 (OT Engine) ← can build in parallel with Phase 1 & 2
```

**Parallel tracks:**
- Phase 1 (Auth) and Phase 2 (CRDT) and Phase 3 (OT) can all run in parallel after Phase 0
- Phase 4 depends only on Phase 1
- Phase 5 depends on Phase 3 + Phase 4
- Phase 6 depends on Phase 2 + Phase 5
- Phase 7 depends on Phase 6

---

## Risk Checkpoints

| After Phase | Risk Check | Action if Blocked |
|-------------|-----------|-------------------|
| Phase 2 | CRDT merge commutative + associative? | Simplify merge rules. Drop vector clocks, use Lamport only. |
| Phase 3 | OT TP1 property holds for all pairs? | Reduce to 3 op types (insert, delete, update). Drop move. |
| Phase 5 | Real-time editing smooth enough? | Increase debounce interval. Simplify block model. |
| Phase 7 | WebRTC negotiation reliable? | Keep as demo-only feature. Clearly document limitations. |
