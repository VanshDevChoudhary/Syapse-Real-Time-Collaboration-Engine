# Claude Code Prompts

## Project: Synapse — Real-Time Collaboration Engine
## Date: March 10, 2026
## Based on: PRD v1.0 + Build Order v1.0

---

## How to Use These Prompts

1. Read CLAUDE.md first — it has git commit rules and code style rules
2. Paste the **Phase Context** block at the START of every session
3. Paste the **Phase Prompt** for the current phase
4. Review output, iterate, verify checkpoint
5. Move to next phase only after checkpoint passes

---

## Phase Context (Paste at START of every session)

```
PROJECT: Synapse — Real-Time Collaboration Engine
STACK: SvelteKit (frontend) + Go (backend) + ScyllaDB + Redis + WebRTC + Docker
DESCRIPTION: Real-time collab engine with custom CRDT presence, offline OT merging, and WebRTC P2P fallback.

DIRECTORY STRUCTURE:
/cmd
  /synapse/main.go          — Go entry point
  /seed/main.go             — Demo data seeder
/internal
  /api/                     — HTTP handlers + middleware
  /ws/                      — WebSocket hub, client, protocol, signaling
  /crdt/                    — Presence CRDT + clock implementations
  /ot/                      — Operational transform engine
  /store/                   — ScyllaDB data access layer
  /auth/                    — JWT + bcrypt
  /config/                  — Environment config
/pkg/types/                 — Shared domain types
/db/migrations/             — CQL schema files
/docs/                      — Design documents
/src                        — SvelteKit app
  /routes/                  — SvelteKit routes
  /lib/                     — Stores, utilities, components
/docker-compose.yml
/.env.example
/.github/workflows/ci.yml

KEY RULES:
- Go: custom errors, godoc on exports, slog for logging, table-driven tests, no ORM
- SvelteKit: TypeScript strict, Svelte 5 runes, Tailwind CSS, no external state library
- ScyllaDB: parameterized CQL via gocql, denormalized by access pattern
- WebSocket: JSON messages with "type" + "payload" structure
- No AI fingerprints in code (see CLAUDE.md for full rules)
- Do NOT auto-commit. Ask me for date/time before every commit.
```

---

## Phase 0: Project Scaffolding

```
Set up the Synapse project from scratch.

Go backend:
- Initialize Go module: github.com/[username]/synapse
- Install: gorilla/websocket, gocql/gocql, redis/go-redis/v9, golang-jwt/jwt/v5, golang.org/x/crypto
- Create cmd/synapse/main.go with a basic HTTP server on :8080
- /health endpoint returns {"status": "ok"}
- internal/config/config.go parses env vars with defaults (see TRD env table)

SvelteKit frontend:
- Create SvelteKit project in /src with TypeScript + Tailwind
- Configure vite proxy: /api/* → http://localhost:8080
- Basic +layout.svelte with Tailwind

Docker Compose:
- Services: scylla (scylladb/scylla:5.4), redis (redis:7-alpine), api (Go), web (SvelteKit dev)
- ScyllaDB with init script that runs db/migrations/001_initial.cql on startup
- Expose: web on 5173, api on 8080, scylla on 9042, redis on 6379

Infrastructure:
- .env.example with all variables documented
- .github/workflows/ci.yml: go build, go vet, npm run build, npm run lint
- .gitignore for Go + Node
- LICENSE (MIT)
- README.md with project name, one-line description, and "Setup coming soon"

Create the CQL migration file db/migrations/001_initial.cql with the full schema from the DB_SCHEMA doc.

Do NOT: add any application logic, auth, WebSocket code, or UI components. This is scaffolding only.
```

---

## Phase 1: Auth + User System

```
Context: Phase 0 complete. Go server runs, ScyllaDB connected, SvelteKit proxying.

Build the auth system:

Go backend:
1. internal/auth/hash.go
   - HashPassword(password string) (string, error) — bcrypt cost 12
   - CheckPassword(password, hash string) error

2. internal/auth/jwt.go
   - Claims struct: UserID, Username, exp, iat
   - GenerateAccessToken(userID, username string) (string, error) — 15min TTL
   - GenerateRefreshToken(userID string) (string, error) — 7 day TTL
   - ValidateAccessToken(tokenString string) (*Claims, error)
   - Config from env: JWT_SECRET, JWT_ACCESS_TTL, JWT_REFRESH_TTL

3. internal/store/scylla.go
   - NewSession(hosts []string, keyspace string) (*gocql.Session, error)
   - Connection pool management

4. internal/store/users.go
   - CreateUser(user) error — insert into users + users_by_email atomically
   - GetUserByEmail(email) (*User, error) — lookup via users_by_email then users
   - GetUserByID(id) (*User, error)

5. internal/store/refresh_tokens.go
   - StoreRefreshToken(hash, userID string, expiresAt time.Time) error — with TTL
   - GetRefreshToken(hash string) (*RefreshToken, error)
   - DeleteRefreshToken(hash string) error

6. internal/api/middleware.go
   - AuthMiddleware — extract Bearer token, validate, set user in context
   - CORSMiddleware — allow SvelteKit origin
   - LoggingMiddleware — slog request/response

7. internal/api/auth.go
   - POST /api/v1/auth/register — validate input, create user, return tokens
   - POST /api/v1/auth/login — validate credentials, return tokens
   - POST /api/v1/auth/refresh — validate refresh token, rotate tokens

8. internal/api/router.go
   - Wire all routes with middleware

SvelteKit frontend:
1. src/lib/stores/auth.ts — writable store for user + tokens, persist in memory (not localStorage)
2. src/lib/api.ts — fetch wrapper that adds auth header, handles 401 → auto-refresh
3. src/routes/login/+page.svelte — email + password form
4. src/routes/register/+page.svelte — email + username + password form
5. src/routes/+layout.svelte — check auth state, redirect unauthenticated users

Acceptance criteria:
- Register creates user, returns tokens
- Login with correct password returns tokens
- Login with wrong password returns 401
- Protected endpoint returns 401 without token, 200 with valid token
- Token refresh works and old refresh token is invalidated
```

---

## Phase 2: CRDT Presence Engine

```
Context: This is the SHOWCASE phase. Code quality and documentation matter more here than anywhere else.

Build the CRDT presence system in Go. No frontend yet — pure Go with comprehensive tests.

1. internal/crdt/clock.go

LamportClock:
- type LamportClock struct { Value uint64 }
- Increment() — local event
- Merge(other LamportClock) — take max + 1
- HappenedBefore(other LamportClock) bool

VectorClock:
- type VectorClock map[string]uint64  (keyed by node/user ID)
- Increment(nodeID string)
- Merge(other VectorClock) — element-wise max
- HappenedBefore(other VectorClock) bool — true if all elements ≤ and at least one <
- Concurrent(other VectorClock) bool — neither happened-before the other

2. internal/crdt/presence.go

PresenceState:
- type PresenceState struct {
    UserID    string
    Cursor    CursorPos       // {BlockID, Offset}
    Selection SelectionRange  // {Start, End} or nil
    Status    map[string]bool // arbitrary status flags
    Typing    bool
    Clock     VectorClock
    UpdatedAt time.Time
  }

Merge function:
- func MergePresence(a, b PresenceState) PresenceState
- If a.Clock.HappenedBefore(b.Clock): return b (b is strictly newer)
- If b.Clock.HappenedBefore(a.Clock): return a (a is strictly newer)
- If concurrent:
  - Cursor: pick the one with higher Lamport-equivalent (sum of vector clock)
  - Selection: same as cursor
  - Status: union of both (a.Status ∪ b.Status)
  - Typing: a.Typing || b.Typing (if either is typing within window, show typing)
  - Clock: merge clocks
  - UpdatedAt: max of both

3. Tests (internal/crdt/*_test.go):

Clock tests:
- Increment increases value
- Merge takes max
- HappenedBefore correct for sequential, concurrent, and equal clocks
- VectorClock concurrent detection

Presence tests (table-driven):
- Strictly newer update wins entirely
- Concurrent updates merge correctly (cursor from higher clock, status unioned)
- Merge is commutative: MergePresence(a, b) == MergePresence(b, a)
- Merge is associative: MergePresence(MergePresence(a, b), c) == MergePresence(a, MergePresence(b, c))
- Merge is idempotent: MergePresence(a, a) == a

Fuzz test:
- Generate random PresenceState pairs with random VectorClocks
- Verify commutativity and associativity for 10,000 iterations
- Use testing.F or custom fuzzer

4. docs/CRDT_DESIGN.md:
- Write the design doc AFTER the implementation is tested
- Problem statement with concrete example of last-write-wins failure
- Lamport clocks: definition, rules, limitation (no causal ordering)
- Vector clocks: why they fix the causal ordering problem
- Merge function spec with pseudocode
- 3 worked examples with actual clock values showing merge steps
- Correctness argument: why CmRDt properties (commutativity, associativity, idempotency) guarantee convergence
- "How to read the code" section pointing to specific functions

Do NOT: build any WebSocket integration, UI, or Redis caching. This phase is pure algorithm + tests + docs.
```

---

## Phase 3: OT Engine

```
Context: CRDT presence engine is built and tested. Now build the OT engine — same level of rigor.

Build the operational transform engine in Go. No integration yet — pure engine with comprehensive tests.

1. internal/ot/operation.go

Define operation types:
- type OpType string (InsertBlock, DeleteBlock, UpdateBlock, MoveBlock)
- type Operation struct {
    ID          string
    Type        OpType
    BlockID     string      // target block (not for InsertBlock)
    AfterID     string      // for InsertBlock: insert after this block
    Content     BlockContent // for InsertBlock and UpdateBlock
    NewPosition int         // for MoveBlock
    UserID      string
    VectorClock VectorClock
    ServerVersion int
  }
- type BlockContent struct {
    Type    string // paragraph, heading, list, code
    Text    string
    Meta    map[string]interface{} // heading level, list style, language
  }

2. internal/ot/transform.go

Transform function signature:
- func Transform(op1, op2 Operation) (op1Prime, op2Prime Operation, err error)
- Returns transformed versions such that: apply(op1) then apply(op2') == apply(op2) then apply(op1')

Transform table (implement each):
| op1 \ op2 | Insert | Delete | Update | Move |
|-----------|--------|--------|--------|------|
| Insert | Adjust positions if same location | No conflict | No conflict | Adjust positions |
| Delete | Adjust target | Both delete = no-op | Delete wins, discard update | Adjust positions |
| Update | No conflict | Discard update (block deleted) | CONFLICT if same block | No conflict |
| Move | Adjust positions | Discard move (block deleted) | No conflict | Resolve position conflict |

For UpdateBlock vs UpdateBlock on same block: return (op1, op2, ErrConflict)
The engine layer creates a ConflictMarker when it gets ErrConflict.

3. internal/ot/compose.go
- func Compose(op1, op2 Operation) (Operation, error)
- Compose sequential operations by the same user into a single operation where possible

4. internal/ot/engine.go
- type Engine struct { store DocumentStore }
- func (e *Engine) ApplyOperation(docID string, op Operation) (*ApplyResult, error)
  - Get current document version and operations since op's base version
  - Transform incoming op against each intervening op
  - If conflict: create ConflictMarker, return it in result
  - If success: apply to document state, increment version, store op in log
  - Return: ApplyResult { TransformedOp, NewVersion, Conflicts []ConflictMarker }

5. Tests:

Unit tests for each transform pair:
- Insert after position 2 + Insert at position 1 → first insert shifts to position 3
- Delete block + Update same block → update discarded
- Update block A + Update block A → conflict returned
- etc. for all 10 pairs (table-driven)

Property test (TP1 verification):
- For random op pairs (op1, op2):
  - transform(op1, op2) → (op1', op2')
  - Apply op1 then op2' to initial state S → S1
  - Apply op2 then op1' to initial state S → S2
  - Assert S1 == S2

Offline merge scenario test:
- Start with document state S
- Fork: user A makes [opA1, opA2, opA3] offline
- Fork: user B makes [opB1, opB2] online (applied to server)
- User A reconnects: transform opA1 against opB1,opB2; then opA2 against results; etc.
- Verify final document is consistent

6. docs/OFFLINE_SYNC.md:
- Problem: offline divergence
- Operation type definitions with examples
- Full transform table with explanations for each cell
- Conflict detection and resolution strategy
- Worked example: offline merge with actual operations
- Edge cases documented

Do NOT: integrate with WebSocket, build UI, or connect to ScyllaDB. Pure engine.
```

---

## Phase 4: WebSocket Hub + Messaging

```
Context: Auth system works (Phase 1). CRDT and OT engines are built and tested (Phases 2-3). Now build the real-time messaging backbone.

1. internal/ws/protocol.go
   - Define all WS message types as constants
   - Message struct: { Type string, Payload json.RawMessage }
   - Typed payload structs for each message type
   - MarshalMessage / UnmarshalMessage helpers

2. internal/ws/client.go
   - type Client struct { hub *Hub, conn *websocket.Conn, userID string, rooms map[string]bool, send chan []byte }
   - readPump goroutine: read messages, route by type, handle disconnect
   - writePump goroutine: drain send channel to conn, handle ping/pong
   - Ping interval: 30s, read deadline: 60s

3. internal/ws/hub.go
   - type Hub struct { clients map[*Client]bool, rooms map[string]map[*Client]bool, register/unregister/broadcast channels }
   - Run() goroutine: process register/unregister/broadcast events
   - JoinRoom(client, roomID) / LeaveRoom(client, roomID)
   - BroadcastToRoom(roomID, message, excludeClient) — send to all in room except sender
   - Connection counter per room (for Phase 7 P2P threshold)

4. internal/store/channels.go
   - CreateChannel, GetChannel, ListChannelsByUser
   - AddMember, RemoveMember, ListMembers

5. internal/store/messages.go
   - InsertMessage(channelID, userID, username, content) — generates timeuuid
   - GetMessages(channelID, limit, beforeCursor) — paginated, newest first

6. internal/api/channels.go
   - GET /api/v1/channels, POST /api/v1/channels
   - POST /api/v1/channels/:id/join
   - GET /api/v1/channels/:id/messages
   - GET /api/v1/channels/:id/members

7. WebSocket message handling:
   - channel:join → add client to room, send recent messages
   - channel:leave → remove from room
   - channel:message → validate, store in ScyllaDB, broadcast to room
   - channel:typing → broadcast to room (don't persist)

8. SvelteKit:
   - src/lib/stores/websocket.ts — singleton WS connection, auto-reconnect with backoff
   - src/lib/stores/channels.ts — channel list store
   - src/lib/stores/messages.ts — per-channel message store
   - src/routes/channels/+page.svelte — channel list with create button
   - src/routes/channels/[id]/+page.svelte — message feed + input
   - src/lib/components/ChannelSidebar.svelte
   - src/lib/components/MessageFeed.svelte — scrollable, load more on scroll up
   - src/lib/components/MessageInput.svelte — text input, send on Enter, typing indicator

Acceptance criteria:
- Two browser tabs: both logged in as different users
- Both join same channel, send messages, see each other's messages instantly
- Messages persist after docker compose restart
- Typing indicator shows when other user is typing
- Message history loads with pagination
```

---

## Phase 5: Document Editor + OT Integration

```
Context: OT engine is built (Phase 3). WebSocket hub handles messaging (Phase 4). Now integrate them.

1. internal/store/documents.go
   - CreateDocument, GetDocument (with blocks), GetDocumentByChannel
   - InsertBlock, UpdateBlock, DeleteBlock, MoveBlock — direct DB operations
   - InsertOperation — append to operation log
   - GetOperationsSince(docID, sinceVersion) — for OT catch-up
   - CreateConflictMarker, ResolveConflictMarker, GetConflicts

2. internal/api/documents.go
   - POST /api/v1/documents — create doc in channel
   - GET /api/v1/documents/:id — get doc with blocks and conflicts
   - GET /api/v1/documents/:id/operations — operation log
   - POST /api/v1/documents/:id/conflicts/:cid/resolve — resolve conflict

3. Integrate OT engine into WebSocket hub:
   - document:join → add client to document room, send current doc state
   - document:leave → remove from room
   - document:operation → route to OT engine:
     a. Engine transforms op against concurrent ops
     b. If success: apply to DB, broadcast transformed op to room
     c. If conflict: create marker, notify all clients with document:conflict

4. SvelteKit:
   - src/lib/stores/document.ts — document state, block list, operation queue
   - src/lib/stores/offline.ts — IndexedDB queue for offline ops, sync on reconnect
   - src/routes/documents/[id]/+page.svelte — document editor page
   - src/lib/components/DocumentEditor.svelte — renders blocks, handles keyboard events
   - src/lib/components/blocks/ParagraphBlock.svelte
   - src/lib/components/blocks/HeadingBlock.svelte
   - src/lib/components/blocks/ListBlock.svelte
   - src/lib/components/blocks/CodeBlock.svelte
   - src/lib/components/ConflictDiff.svelte:
     - Shows version A and version B side by side
     - "Keep mine", "Keep theirs", "Edit merge" buttons
     - On resolve: sends resolution to REST endpoint, removes marker from UI
   - Offline detection: listen to navigator.onLine, switch to offline mode
   - Offline queue: operations stored in IndexedDB with vector clock
   - Reconnect flow: send all queued ops, handle OT results

Acceptance criteria:
- Create document from channel view
- Add/edit/delete blocks of different types
- Two users see each other's edits in real-time
- Simulate offline: disconnect network, make edits, reconnect → edits merge
- Concurrent edit on same block → conflict UI appears
- Resolve conflict → document updates for both users
```

---

## Phase 6: Presence UI + CRDT Integration

```
Context: CRDT presence engine (Phase 2) and document editor (Phase 5) both work. Wire them together.

1. Go backend:
   - In WebSocket hub, add presence:update handler:
     a. Receive presence update from client
     b. Get current room presence from Redis hash
     c. Merge incoming state with existing state via CRDT MergePresence
     d. Store merged state in Redis (with 30s TTL)
     e. Broadcast merged presence:state to all clients in room
   - Stale presence goroutine: every 10s, check Redis TTLs, broadcast removals
   - Redis operations: HSET/HGET on presence:{room_type}:{room_id}

2. SvelteKit:
   - src/lib/stores/presence.ts:
     - Receives presence:state broadcasts
     - Maintains reactive map of user_id → PresenceState per room
     - Sends local presence updates on cursor move, selection change, typing
     - Debounce: 50ms for cursor/selection, immediate for typing
   - src/lib/components/PresenceOverlay.svelte:
     - Renders colored cursor indicators on document blocks
     - Shows username label next to cursor
     - Renders selection highlight with user-specific color
     - Shows small avatar on the block being edited
   - src/lib/components/PresenceAvatars.svelte:
     - Row of user avatars in document header showing who's active
   - Update ChannelSidebar: show green/gray dot for online/offline per member
   - Update MessageFeed: typing indicator bar at bottom ("alice is typing...")

Color assignment:
- Assign each user a consistent color from a palette (hash userID → color index)
- Palette: 8 distinct colors that work on both light and dark backgrounds

Acceptance criteria:
- Two users in same document see each other's cursors with their name and color
- Moving cursor in one tab updates in the other within 100ms
- Selecting text shows colored highlight in the other tab
- Typing in a channel shows "X is typing..." in the other tab
- Closing a tab removes presence within 30 seconds
- Channel sidebar shows online/offline status
```

---

## Phase 7: WebRTC P2P Fallback

```
Context: Presence works via server relay (Phase 6). Now add P2P fallback.

1. internal/ws/signaling.go:
   - Handle webrtc:offer, webrtc:answer, webrtc:ice messages
   - Simply relay these between the specified source and target clients
   - No complex logic — the hub is just a signaling server

2. Add to hub.go:
   - Track connection count per room
   - When room count exceeds config.P2PThreshold:
     a. Send system:negotiate-p2p to all clients in room
     b. Include list of peer user IDs

3. SvelteKit — src/lib/webrtc/manager.ts:
   - On receiving system:negotiate-p2p:
     a. Check WebRTC support (RTCPeerConnection available?)
     b. For each peer in the list (that we don't already have a channel with):
        - Create RTCPeerConnection with STUN config: stun:stun.l.google.com:19302
        - Create RTCDataChannel named "presence"
        - Create SDP offer, send via webrtc:offer through WebSocket
     c. On receiving webrtc:offer:
        - Create RTCPeerConnection
        - Set remote description, create answer, send via webrtc:answer
     d. Handle ICE candidates: webrtc:ice relay
     e. On data channel open:
        - Set flag: presenceTransport = 'p2p'
        - Route subsequent presence updates through data channel
        - Stop sending presence updates via WebSocket
     f. On data channel close or error:
        - Set flag: presenceTransport = 'server'
        - Resume sending presence updates via WebSocket
        - No user-visible error

4. src/lib/components/TransportIndicator.svelte:
   - Small badge in document header
   - Shows "Server" (default) or "P2P" with a small icon
   - Tooltip: "Presence updates are being sent via [server relay / peer-to-peer]"

5. src/lib/components/OfflineIndicator.svelte:
   - Shows when WebSocket disconnects
   - Shows sync progress when reconnecting with queued operations

6. CRITICAL ENFORCEMENT:
   - Document operations (document:operation) MUST always go through WebSocket
   - Only presence:update messages route through WebRTC when in P2P mode
   - Add a check in the WebRTC data channel handler that rejects non-presence messages

Testing approach:
- Set P2P_THRESHOLD=2 in .env
- Open 3 browser tabs logged in as different users
- Third tab joining should trigger P2P negotiation
- Verify in Network tab: presence updates go via DataChannel
- Verify: document edits still go via WebSocket
- Close one tab → remaining tabs fall back to server relay

Acceptance criteria:
- Normal operation: presence via server, TransportIndicator shows "Server"
- Exceeding threshold: P2P negotiation happens, indicator shows "P2P"
- Presence still works correctly in P2P mode
- Documents NEVER go through P2P
- WebRTC failure → seamless fallback, indicator returns to "Server"
```

---

## Phase 8: Seed Data + Demo Scenarios

```
Context: All features work. Now make the demo compelling.

Build cmd/seed/main.go:

1. Connect to ScyllaDB
2. Create demo users:
   - alice (alice@demo.com / password123)
   - bob (bob@demo.com / password123)
3. Create channels:
   - "engineering" — alice creates, bob joins
   - "design" — bob creates, alice joins
4. Seed messages in "engineering":
   - 20-30 realistic messages between alice and bob about a feature
   - Vary message lengths naturally
5. Create a document "Architecture Notes" in engineering channel:
   - 5-6 blocks of different types (heading, paragraphs, a code block, a list)
   - Set version and operation log as if it was built up over time
6. Create conflict scenarios:
   - One UNRESOLVED conflict: alice and bob both edited the same paragraph offline
   - One RESOLVED conflict: showing what a resolved conflict looks like in history
7. Print summary of what was seeded

Update docker-compose.yml:
- Add a seed service that runs after ScyllaDB is ready
- Or document: docker compose exec api go run cmd/seed/main.go

Update README with login credentials for demo users.

Acceptance criteria:
- docker compose up → seed runs → immediate demo-ready state
- Login as alice: see channels, messages, document with conflict
- Login as bob in another tab: see same state, demonstrate collaboration
```

---

## Phase 9: Polish + CI + README

```
Context: Everything works. Make it presentable.

1. Error handling audit:
   - Every API endpoint returns structured error JSON
   - WebSocket errors send system:error message
   - Frontend shows toast/notification on errors
   - No unhandled promise rejections in SvelteKit

2. Loading and empty states:
   - Skeleton loaders for message feed, document blocks
   - Empty state for: no channels ("Create your first channel"), no messages ("Start the conversation"), no documents
   - Loading spinner during auth check on app load

3. README.md — make it compelling:
   ```
   # synapse

   A real-time collaboration engine that implements the hard parts from scratch.

   [one-paragraph description of what makes this project interesting]

   ## The Three Hard Problems

   ### 1. Custom Presence CRDT
   [2-3 sentences + link to docs/CRDT_DESIGN.md]

   ### 2. Offline Document Merging
   [2-3 sentences + link to docs/OFFLINE_SYNC.md]

   ### 3. WebRTC P2P Fallback
   [2-3 sentences]

   ## Quick Start
   docker compose up
   Open http://localhost:5173
   Login: alice@demo.com / password123

   ## Architecture
   [text diagram from TRD]

   ## Key Files
   [list from PRD section 8]

   ## Tech Stack
   [brief list with one-line reasoning per choice]

   ## Known Issues / Roadmap
   - [ ] Rich text within blocks (V2)
   - [ ] File sharing (V2)
   - [ ] Full-text search (V2)

   ## License
   MIT
   ```

4. CI finalization:
   - go test ./... (including fuzz with short duration)
   - go vet ./...
   - golangci-lint run
   - cd src && npm run build && npm run lint
   - Docker build check

5. Final doc pass:
   - Re-read CRDT_DESIGN.md and OFFLINE_SYNC.md with fresh eyes
   - Ensure code references point to actual file paths
   - Fix any stale examples

Acceptance criteria:
- Clone → docker compose up → demo works in under 2 minutes
- README tells the story without being verbose
- CI is green
- Design docs are polished and reference correct code paths
- No console errors in browser during normal use
```
