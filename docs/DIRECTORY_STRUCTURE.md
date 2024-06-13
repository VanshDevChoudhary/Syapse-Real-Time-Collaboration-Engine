# Synapse — Full Directory Structure

This is the target directory structure for the complete project. Build incrementally per the Build Order.

```
synapse/
├── .env.example
├── .gitignore
├── .github/
│   └── workflows/
│       └── ci.yml
├── docker-compose.yml
├── Dockerfile                  # Go backend
├── Dockerfile.web              # SvelteKit frontend
├── LICENSE
├── README.md
├── go.mod
├── go.sum
│
├── cmd/
│   ├── synapse/
│   │   └── main.go             # Entry point — wire deps, start server
│   └── seed/
│       └── main.go             # Demo data seeder
│
├── internal/
│   ├── api/
│   │   ├── router.go           # HTTP router, route registration
│   │   ├── middleware.go        # Auth, CORS, logging middleware
│   │   ├── auth.go             # Register, login, refresh handlers
│   │   ├── channels.go         # Channel CRUD handlers
│   │   └── documents.go        # Document CRUD + conflict resolution handlers
│   │
│   ├── ws/
│   │   ├── hub.go              # Connection hub, room management, broadcast
│   │   ├── client.go           # Per-client read/write pump goroutines
│   │   ├── protocol.go         # Message types, serialization
│   │   └── signaling.go        # WebRTC SDP/ICE relay
│   │
│   ├── crdt/
│   │   ├── clock.go            # Lamport clock + vector clock
│   │   ├── clock_test.go       # Clock unit tests
│   │   ├── presence.go         # PresenceState + merge function ★ SHOWCASE
│   │   └── presence_test.go    # Merge tests + fuzz tests ★ SHOWCASE
│   │
│   ├── ot/
│   │   ├── operation.go        # Operation type definitions
│   │   ├── transform.go        # Transform functions (all pairs) ★ SHOWCASE
│   │   ├── transform_test.go   # TP1 property tests ★ SHOWCASE
│   │   ├── compose.go          # Operation composition
│   │   └── engine.go           # OT orchestrator
│   │
│   ├── store/
│   │   ├── scylla.go           # ScyllaDB session management
│   │   ├── users.go            # User CRUD
│   │   ├── channels.go         # Channel + member CRUD
│   │   ├── messages.go         # Message insert + paginated reads
│   │   ├── documents.go        # Document + block + operation CRUD
│   │   └── refresh_tokens.go   # Refresh token storage
│   │
│   ├── auth/
│   │   ├── jwt.go              # Token generation + validation
│   │   └── hash.go             # bcrypt password hashing
│   │
│   └── config/
│       └── config.go           # Env var parsing with defaults
│
├── pkg/
│   └── types/
│       └── models.go           # Shared domain types (User, Channel, Message, etc.)
│
├── db/
│   └── migrations/
│       └── 001_initial.cql     # Full ScyllaDB schema
│
├── docs/
│   ├── CRDT_DESIGN.md          # ★ SHOWCASE — CRDT algorithm design doc
│   └── OFFLINE_SYNC.md         # ★ SHOWCASE — OT merge strategy design doc
│
└── src/                        # SvelteKit app
    ├── package.json
    ├── svelte.config.js
    ├── tsconfig.json
    ├── vite.config.ts
    ├── tailwind.config.ts
    │
    ├── src/
    │   ├── app.html
    │   ├── app.css              # Tailwind imports
    │   │
    │   ├── lib/
    │   │   ├── api.ts           # Authenticated fetch wrapper
    │   │   ├── stores/
    │   │   │   ├── auth.ts      # Auth state + token management
    │   │   │   ├── websocket.ts # WS connection, reconnect, message dispatch
    │   │   │   ├── channels.ts  # Channel list state
    │   │   │   ├── messages.ts  # Per-channel message state
    │   │   │   ├── document.ts  # Document state + operation queue
    │   │   │   ├── presence.ts  # Room presence state (from CRDT)
    │   │   │   └── offline.ts   # IndexedDB offline queue
    │   │   │
    │   │   ├── components/
    │   │   │   ├── ChannelSidebar.svelte
    │   │   │   ├── MessageFeed.svelte
    │   │   │   ├── MessageInput.svelte
    │   │   │   ├── DocumentEditor.svelte
    │   │   │   ├── PresenceOverlay.svelte
    │   │   │   ├── PresenceAvatars.svelte
    │   │   │   ├── ConflictDiff.svelte
    │   │   │   ├── TransportIndicator.svelte
    │   │   │   └── OfflineIndicator.svelte
    │   │   │
    │   │   ├── blocks/
    │   │   │   ├── ParagraphBlock.svelte
    │   │   │   ├── HeadingBlock.svelte
    │   │   │   ├── ListBlock.svelte
    │   │   │   └── CodeBlock.svelte
    │   │   │
    │   │   └── webrtc/
    │   │       └── manager.ts   # WebRTC peer connection management
    │   │
    │   └── routes/
    │       ├── +layout.svelte   # App shell, auth guard
    │       ├── +page.svelte     # Redirect to /channels
    │       ├── login/
    │       │   └── +page.svelte
    │       ├── register/
    │       │   └── +page.svelte
    │       ├── channels/
    │       │   ├── +page.svelte         # Channel list
    │       │   └── [id]/
    │       │       └── +page.svelte     # Channel messages
    │       └── documents/
    │           └── [id]/
    │               └── +page.svelte     # Document editor
    │
    └── static/
        └── favicon.png
```

Files marked ★ SHOWCASE are what a reviewer will look at first.
