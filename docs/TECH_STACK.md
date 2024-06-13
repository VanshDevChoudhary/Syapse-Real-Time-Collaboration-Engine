# Technology Stack Decision Document

## Project: Synapse — Real-Time Collaboration Engine
## Date: March 10, 2026

---

## Decision Summary

| Layer | Chosen | Runner-up | Confidence |
|-------|--------|-----------|-----------|
| Frontend Framework | SvelteKit | Next.js | High |
| Frontend Language | TypeScript (strict) | — | High |
| Styling | Tailwind CSS | — | High |
| Backend Language | Go | Rust | High |
| WebSocket Library | gorilla/websocket | nhooyr/websocket | High |
| Primary Database | ScyllaDB | PostgreSQL | Medium |
| Cache / PubSub | Redis 7 | — | High |
| Auth | Custom JWT (Go) | — | High |
| Real-time Protocol | WebSocket + WebRTC | Socket.IO | High |
| Containerization | Docker Compose | — | High |
| CI | GitHub Actions | — | High |

---

## Detailed Analysis

### Frontend Framework

**Chosen: SvelteKit**

| Option | Pros | Cons | Fit |
|--------|------|------|-----|
| SvelteKit | Reactive by default, less boilerplate, compiles to vanilla JS, great DX, shows range beyond React | Smaller ecosystem, fewer component libraries | ⭐ Best fit |
| Next.js | Massive ecosystem, SSR/SSG built-in, Shivang knows it well | Already used in other portfolio projects, overkill SSR for a real-time SPA | Good |
| Remix | Good data loading patterns, React-based | Still React, less differentiation for portfolio | Weak |

**Decision rationale:** Synapse is a portfolio project. Shivang already has Next.js projects (StakeVault, nexus-ai). Using SvelteKit demonstrates frontend versatility and is genuinely better suited for real-time UI — Svelte's fine-grained reactivity means presence updates and cursor positions re-render efficiently without virtual DOM diffing.

**Trade-offs accepted:** Smaller component ecosystem means building more from scratch. No shadcn/ui equivalent — Tailwind utility classes directly.

### Backend Language

**Chosen: Go**

| Option | Pros | Cons | Fit |
|--------|------|------|-----|
| Go | Goroutines perfect for concurrent WS connections, strong systems language signal, fast compilation, explicit error handling | Verbose, no generics-heavy patterns, no sum types | ⭐ Best fit |
| Rust | Maximum systems credibility, memory safety, async with Tokio | Steep learning curve for this timeline, compile times, overkill for portfolio demo | Good but slow to build |
| Node.js (TypeScript) | Fast development, shared language with frontend | Not a systems language, poor signal for protocol engineering roles | Weak |

**Decision rationale:** Go is the lingua franca of infrastructure and distributed systems. Protocol engineering roles (Aave, Compound) value Go proficiency. Goroutines are a natural fit for the WebSocket hub pattern — each client gets its own goroutine pair (read pump + write pump) with channels for coordination. The concurrency model maps directly to the problem domain.

**Trade-offs accepted:** More verbose than Node.js. No algebraic data types means operation types are struct+enum rather than sum types. Acceptable.

### Primary Database

**Chosen: ScyllaDB**

| Option | Pros | Cons | Fit |
|--------|------|------|-----|
| ScyllaDB | Wide-column perfect for time-series messages, partition-per-channel maps to access pattern, shows database knowledge range | Operational complexity, no JOINs, eventual consistency requires careful modeling | ⭐ Best fit |
| PostgreSQL | Familiar, ACID, JOINs, great tooling | Wrong data model for time-series messages at scale, doesn't differentiate portfolio | Good for simple CRUD |
| MongoDB | Flexible schema, decent for documents | Neither relational nor optimized for time-series, worst of both worlds | Weak |

**Decision rationale:** Messages in a collaboration engine are time-series data — append-mostly, read-recent, partitioned by channel. ScyllaDB's wide-column model (partition key = channel_id, clustering key = timeuuid) is the textbook choice. Using it demonstrates understanding of when NOT to use PostgreSQL, which is itself a portfolio signal.

**Trade-offs accepted:** No JOINs means denormalized data and manual consistency. Schema migrations are additive-only. Docker Compose setup is more complex. These are acceptable costs for the portfolio signal.

### Real-time Protocol

**Chosen: WebSocket (primary) + WebRTC (P2P fallback)**

| Option | Pros | Cons | Fit |
|--------|------|------|-----|
| Raw WebSocket + WebRTC | Full control, demonstrates protocol-level knowledge, no abstraction hiding the hard parts | More code to write, handle reconnection manually | ⭐ Best fit |
| Socket.IO | Auto-reconnection, rooms, fallback transports | Hides the protocol, abstraction leak on Go side, bad portfolio signal | Weak |
| SSE + WebSocket | SSE for server→client, WS for bidirectional | SSE can't do P2P, adds protocol complexity | Weak |

**Decision rationale:** The whole point of this project is protocol-level implementation. Using Socket.IO would hide the exact things we want to showcase. Raw WebSocket gives full control over the message protocol, and WebRTC data channels for P2P presence is a distinct architectural feature.

**Trade-offs accepted:** Must implement reconnection logic, heartbeats, and connection lifecycle manually. More code, but it's code that demonstrates competence.

---

## Compatibility Matrix

| Pairing | Compatibility | Notes |
|---------|--------------|-------|
| SvelteKit + Go backend | ✅ Excellent | SvelteKit proxies API calls in dev, static build served by Go in prod |
| Go + ScyllaDB | ✅ Excellent | gocql is mature, widely used |
| Go + Redis | ✅ Excellent | go-redis is battle-tested |
| Go + gorilla/websocket | ✅ Excellent | De facto Go WebSocket library |
| SvelteKit + WebRTC | ✅ Excellent | Browser native APIs, no library needed |
| ScyllaDB + Redis | ✅ Excellent | ScyllaDB for persistence, Redis for ephemeral — clean separation |
| Docker Compose (all) | ✅ Excellent | ScyllaDB, Redis, Go, SvelteKit all have official Docker images |

---

## Cost Estimate (Monthly)

| Service | Free Tier | Paid Tier |
|---------|-----------|-----------|
| Docker (local) | Free | N/A |
| GitHub (repo + Actions) | Free (2000 min/mo) | N/A |
| Google STUN servers | Free | N/A |
| **Total (V1)** | **$0/mo** | |

This project runs entirely locally. No cloud services required for demo.

---

## Stack Diagram

```
┌──────────────────────────────────────────────┐
│              Docker Compose Network           │
│                                              │
│  ┌──────────┐     ┌──────────────────────┐   │
│  │ SvelteKit│────→│    Go Backend        │   │
│  │  :5173   │ API │    :8080             │   │
│  │          │◄────│  ┌────────────────┐  │   │
│  │  Svelte  │ WS  │  │  WebSocket Hub │  │   │
│  │  stores  │◄───→│  │  CRDT Engine   │  │   │
│  │  WebRTC  │     │  │  OT Engine     │  │   │
│  └──────────┘     │  └────────────────┘  │   │
│                   │          │    │       │   │
│                   └──────────┼────┼───────┘   │
│                              │    │           │
│                    ┌─────────┘    └────────┐  │
│                    ▼                       ▼  │
│              ┌──────────┐          ┌───────┐  │
│              │ ScyllaDB │          │ Redis │  │
│              │  :9042   │          │ :6379 │  │
│              └──────────┘          └───────┘  │
└──────────────────────────────────────────────┘
```
