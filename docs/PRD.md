# Product Requirements Document (PRD)

## 1. Product Overview

**Project Name:** Synapse — Real-Time Collaboration Engine
**Builder:** Shivang
**Date:** March 10, 2026
**Version:** 1.0
**Mode:** Builder (Portfolio Project)

### 1.1 One-Liner

A real-time collaboration engine with custom CRDT presence, offline document merging via operational transforms, and WebRTC P2P fallback — built with SvelteKit and Go.

### 1.2 Problem Statement

Real-time collaboration is one of the hardest problems in distributed systems. Existing portfolio projects in this space either use off-the-shelf solutions (Yjs, Automerge) or demo toy implementations that don't handle the hard edges: concurrent presence conflicts, offline-to-online merge, and server load degradation.

This project demonstrates implementation-level understanding of CRDTs, vector clocks, operational transforms, and WebRTC peer negotiation — the exact primitives that power tools like Figma, Notion, and Google Docs.

### 1.3 Target Audience

DeFi protocol engineering teams and distributed systems roles at companies like Aave, Compound, Uniswap, Figma, and similar. The audience is hiring managers and senior engineers evaluating Shivang's ability to build complex, stateful distributed systems.

### 1.4 Success Criteria

- Project runs locally via `docker compose up` with zero manual setup
- CRDT presence merges correctly under simulated concurrent edits (fuzz tested)
- Offline edits merge deterministically with conflict resolution UI visible
- WebRTC P2P presence degrades gracefully when signaling fails
- Design docs (`CRDT_DESIGN.md`, `OFFLINE_SYNC.md`) explain algorithms with worked examples
- Clean GitHub repo with conventional commits, CI passing, comprehensive README

---

## 2. Feature Breakdown

### 2.1 🚀 V1 — MUST SHIP

These are the three hard problems that define the project. Without these, it's just another chat app.

**1. Custom Presence CRDT with Vector Clocks**
Why V1: This IS the project. Demonstrates distributed systems fundamentals — Lamport timestamps, causal ordering, state merging.

**2. Offline Document Merging with Operational Transforms**
Why V1: Shows understanding of OT — the algorithm behind Google Docs. Combined with conflict resolution UI, it's a complete distributed editing solution.

**3. WebRTC P2P Fallback for Presence**
Why V1: Shows systems thinking about degradation and scalability. Server detects load, clients self-organize into peer mesh.

**4. Real-Time Messaging (Channels + Threads)**
Why V1: The collaboration context that presence and documents exist within. Without it, there's nothing to collaborate on.

**5. Block-Based Document Editor**
Why V1: The canvas for OT and conflict resolution. Doesn't need to be Notion-quality — needs to support enough block types to demonstrate merging.

**6. Conflict Resolution UI**
Why V1: The visible proof that the OT engine works. Side-by-side diff with accept/reject per change.

**7. Design Documentation (CRDT_DESIGN.md, OFFLINE_SYNC.md)**
Why V1: These are arguably more important than the code for portfolio purposes. They show the thinking.

### 2.2 📦 V2 — NEXT RELEASE

- **File sharing with versioning** — Drag-and-drop upload, preview, version history
- **Search across messages and documents** — Full-text search via ScyllaDB or external index
- **Read receipts** — Per-message delivery/read status
- **Channel management** — Archive, member roles, permissions
- **Threaded conversations** — Nested replies within channels
- **User profiles and settings** — Avatar, display name, notification preferences

### 2.3 🔮 V3+ — VISION

- **Multi-document workspaces** — Notion-style sidebar with nested pages
- **Permissions and sharing** — Granular document/channel access control
- **Plugin/extension system** — Custom block types, integrations
- **E2E encryption** — Signal protocol for messages, key exchange for documents
- **Horizontal scaling** — Multi-node Go backend with consistent hashing
- **Mobile clients** — React Native or native iOS/Android

---

## 3. User Roles

| Role | V1? | Description |
|------|-----|-------------|
| User | Yes | Can send messages, edit documents, see presence, go offline/online |
| Demo Observer | Yes | Pre-seeded second user for demonstrating concurrent edits |

No admin role in V1. Shivang IS the admin. Database scripts handle any management.

---

## 4. Functional Requirements (V1 Only)

### 4.1 Custom Presence CRDT

**Priority:** 🚀 V1 MUST SHIP — Core differentiator

**Requirements:**
- FR-1.1: Each user's presence state includes cursor position, selection range, typing indicator, custom status, and last active timestamp
- FR-1.2: Presence updates carry Lamport timestamps from the originating client
- FR-1.3: When two presence updates are concurrent (neither happened-before the other per vector clock ordering), the engine MERGES states rather than overwriting
- FR-1.4: Merge rules: cursor = latest timestamp wins, selection = latest timestamp wins, status = union of active flags, typing = OR of indicators within a 3-second window
- FR-1.5: Each client maintains a local vector clock incremented on every local presence event
- FR-1.6: Presence state is rendered in the UI: colored cursors, selection highlights, user avatars on active document blocks, typing indicators in channels
- FR-1.7: Presence CRDT logic is implemented in Go (`internal/crdt/presence.go`) with a pure merge function that is independently testable
- FR-1.8: Fuzz tests verify that random concurrent presence updates always converge to the same state regardless of delivery order

**Done When:**
- Two browser tabs with different users can edit simultaneously and both see correct merged presence
- Fuzz test suite passes 10,000 random scenarios without divergence
- `docs/CRDT_DESIGN.md` documents the algorithm with worked merge examples

### 4.2 Offline Document Merging with OT

**Priority:** 🚀 V1 MUST SHIP — Core differentiator

**Requirements:**
- FR-2.1: Documents are composed of JSON blocks (paragraph, heading, list, code)
- FR-2.2: Each edit operation is represented as an operation object: insert_block, delete_block, update_block, move_block
- FR-2.3: When a client goes offline, edits queue in IndexedDB with vector timestamps
- FR-2.4: On reconnect, queued operations are sent to the server
- FR-2.5: The server's OT engine transforms each offline operation against all operations that occurred while the client was offline
- FR-2.6: Auto-resolvable conflicts (different blocks edited) merge silently
- FR-2.7: Non-resolvable conflicts (same block, incompatible edits) create a conflict marker stored in the document
- FR-2.8: OT transform functions are implemented in Go (`internal/ot/transform.go`) and are commutative where possible
- FR-2.9: The OT engine is tested with property-based tests verifying that transform(op1, op2) composed with op2 equals transform(op2, op1) composed with op1

**Done When:**
- User can disconnect (simulated), make edits, reconnect, and see merged document
- Conflicting edits on the same block surface the conflict resolution UI
- `docs/OFFLINE_SYNC.md` documents the OT strategy with transform tables
- Property-based tests pass for all operation type combinations

### 4.3 Conflict Resolution UI

**Priority:** 🚀 V1 MUST SHIP — Visual proof of OT engine

**Requirements:**
- FR-3.1: When a conflict marker exists in a document, the UI renders a side-by-side diff component
- FR-3.2: The diff shows "Your version" and "Their version" of the conflicting block
- FR-3.3: User can choose "Keep mine", "Keep theirs", or manually edit the merged result
- FR-3.4: Resolving a conflict removes the conflict marker and applies the chosen version as a new operation
- FR-3.5: Unresolved conflicts are visually distinct (highlighted border, warning icon)

**Done When:**
- Conflict resolution component renders correctly for text block conflicts
- Choosing a resolution updates the document and syncs to other clients
- At least 3 conflict scenarios are demonstrable in the seed data

### 4.4 WebRTC P2P Fallback for Presence

**Priority:** 🚀 V1 MUST SHIP — Core differentiator

**Requirements:**
- FR-4.1: Under normal load, all presence updates relay through the Go WebSocket server
- FR-4.2: The server monitors connection count; when exceeding a configurable threshold (default: 50 for demo, concept is 1000), it sends a "negotiate-p2p" signal to clients in the same room
- FR-4.3: Clients use the WebSocket connection as a signaling channel to exchange WebRTC SDP offers/answers
- FR-4.4: Once a WebRTC data channel is established, presence updates route P2P instead of through the server
- FR-4.5: Document operations ALWAYS go through the server (consistency guarantee)
- FR-4.6: If WebRTC negotiation fails or the data channel closes, clients seamlessly fall back to server relay with no user-visible interruption
- FR-4.7: A status indicator shows the current transport mode (server relay vs P2P)

**Done When:**
- Presence works via server relay by default
- Simulating high load triggers P2P negotiation (observable in network tab and UI indicator)
- Killing the WebRTC connection causes seamless fallback to server relay
- No document operations ever go through P2P

### 4.5 Real-Time Messaging

**Priority:** 🚀 V1 MUST SHIP — Collaboration context

**Requirements:**
- FR-5.1: Users can create and join channels
- FR-5.2: Messages are sent and received in real-time via WebSocket
- FR-5.3: Messages persist in ScyllaDB and survive server restarts
- FR-5.4: Channel message history loads on join with pagination (most recent first)
- FR-5.5: Typing indicators show which users are currently typing in a channel
- FR-5.6: Online/offline status visible per user in the channel member list

**Done When:**
- Two users can send and receive messages in real-time
- Messages persist across server restarts
- Typing indicators work with <300ms latency

### 4.6 Block-Based Document Editor

**Priority:** 🚀 V1 MUST SHIP — Canvas for OT

**Requirements:**
- FR-6.1: Documents consist of ordered blocks with types: paragraph, heading (h1-h3), bulleted list, numbered list, code
- FR-6.2: Users can add, edit, delete, and reorder blocks
- FR-6.3: Each block has a unique ID and a version counter
- FR-6.4: Real-time collaborative editing — multiple users see each other's changes as they type
- FR-6.5: Edits generate operation objects consumed by the OT engine
- FR-6.6: The editor does NOT need rich text within blocks (bold, italic, etc.) — plain text per block is sufficient for V1

**Done When:**
- User can create a document with mixed block types
- Two users editing the same document see each other's changes in real-time
- Block operations feed correctly into the OT pipeline

### 4.7 Design Documentation

**Priority:** 🚀 V1 MUST SHIP — Portfolio differentiator

**Requirements:**
- FR-7.1: `docs/CRDT_DESIGN.md` covers: problem statement, why last-write-wins fails, Lamport clock algorithm, vector clock extension, merge function specification, worked examples with diagrams, correctness argument
- FR-7.2: `docs/OFFLINE_SYNC.md` covers: problem statement, operation types, transform function definitions (transform table for all op pairs), conflict detection rules, resolution strategy, worked example of offline merge, edge cases
- FR-7.3: Both documents explain REASONING and TRADEOFFS, not just describe what exists
- FR-7.4: Include ASCII diagrams or references to visual diagrams where they aid understanding

**Done When:**
- A senior distributed systems engineer can read the docs and understand the design without looking at code
- Docs reference specific source files for implementation details

---

## 5. Non-Functional Requirements

- **Performance:** WebSocket messages delivered <100ms latency in local Docker environment. Document operations processed <50ms server-side.
- **Security:** JWT auth with refresh tokens. Input validation on all API endpoints. WebSocket connections authenticated. No plaintext password storage (bcrypt).
- **Scale target:** Handles 20 concurrent users in Docker Compose setup. The architecture DOCUMENTS how it would scale (design docs), but V1 doesn't need to prove it.
- **Device support:** Desktop browsers only (Chrome, Firefox). No mobile optimization in V1.
- **Reliability:** Graceful degradation on WebRTC failure. Offline queue survives browser refresh (IndexedDB). Server restart doesn't lose messages.

---

## 6. Technical Specifications

| Component | Technology | Why |
|-----------|-----------|-----|
| Frontend | SvelteKit + TypeScript + Tailwind CSS | Shows frontend range beyond React/Next.js. Svelte's reactivity model suits real-time UIs. |
| Backend | Go (net/http + gorilla/websocket) | Systems language. Shows Go proficiency for protocol engineering roles. Goroutines natural fit for concurrent connections. |
| Primary DB | ScyllaDB | Wide-column store optimized for time-series message data. Shows knowledge beyond PostgreSQL. |
| Cache/PubSub | Redis | Ephemeral presence cache + pub/sub for multi-node message routing. |
| Real-time | WebSocket (primary) + WebRTC (fallback) | WebSocket for reliability, WebRTC for P2P presence offload. |
| Auth | Custom JWT (Go) | No third-party provider — shows auth implementation knowledge. |
| Infrastructure | Docker Compose | One-command local setup. No cloud dependencies for demo. |
| CI | GitHub Actions | Go test + vitest + lint on every push. |

---

## 7. Data Model (V1)

### Core Entities

- **User**: id, username, email, password_hash, avatar_url, created_at
- **Channel**: id, name, description, created_by, created_at, updated_at
- **ChannelMember**: channel_id, user_id, joined_at, role (member/owner)
- **Message**: channel_id, message_id (timeuuid), user_id, content, created_at, updated_at
- **Document**: id, title, channel_id, created_by, version, created_at, updated_at
- **DocumentBlock**: document_id, block_id, type, content (jsonb), position, version, created_at, updated_at
- **DocumentOperation**: document_id, operation_id (timeuuid), user_id, op_type, op_data (json), vector_clock (json), created_at
- **ConflictMarker**: document_id, block_id, conflict_id, version_a (json), version_b (json), resolved, resolved_by, created_at

### Entity Relationships

- User → many ChannelMember → many Channel (many-to-many via membership)
- Channel → many Message (time-series, partitioned by channel_id)
- Channel → many Document
- Document → many DocumentBlock (ordered by position)
- Document → many DocumentOperation (append-only log)
- DocumentBlock → zero or one ConflictMarker (when conflict exists)

---

## 8. Key Showcase Files

These files are what a reviewer will look at first:

```
docs/CRDT_DESIGN.md                    — Vector clock CRDT algorithm with merge examples
docs/OFFLINE_SYNC.md                   — OT merge strategy, conflict detection, resolution rules
internal/crdt/presence.go              — The CRDT merge implementation (showcase file)
internal/ot/transform.go              — Operational transform engine
src/src/lib/components/ConflictDiff.svelte — Conflict resolution UI
internal/crdt/presence_test.go         — Fuzz tests: random concurrent edits always converge
internal/ot/transform_test.go          — Property-based tests for OT transform functions
```

---

## 9. Open Questions

- 🤔 **ScyllaDB vs PostgreSQL for V1?** — ScyllaDB is the right choice architecturally (time-series messages, wide-column for presence), but adds operational complexity. Could use PostgreSQL for V1 and document the ScyllaDB migration path. Decision: Use ScyllaDB — the operational complexity IS the portfolio signal.
- 🤔 **How complex should the block editor be?** — Bare minimum: plain text blocks with type metadata. No inline formatting. Rich text is V2.
- 🤔 **WebRTC STUN/TURN for demo?** — STUN only (Google's public STUN servers). TURN adds infrastructure cost. Document the TURN requirement for production.

---

## Revision History

| Version | Date | Changes |
|---------|------|---------|
| 1.0 | March 10, 2026 | Initial PRD |
