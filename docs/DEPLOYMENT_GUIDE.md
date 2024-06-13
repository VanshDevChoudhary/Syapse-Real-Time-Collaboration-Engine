# Deployment Guide

## Project: Synapse — Real-Time Collaboration Engine
## Target: Docker Compose (local) — this is a portfolio project, not a production deploy
## Date: March 10, 2026

---

## Prerequisites

- [ ] Docker Desktop installed (or Docker Engine + Docker Compose v2)
- [ ] Git installed
- [ ] Go 1.22+ installed (for running seed script outside container, optional)
- [ ] Node.js 20+ installed (for SvelteKit dev outside container, optional)

---

## Environment Variables

| Variable | Default | Where to set |
|----------|---------|-------------|
| PORT | 8080 | .env |
| SCYLLA_HOSTS | scylla:9042 | .env (Docker internal) |
| SCYLLA_KEYSPACE | synapse | .env |
| REDIS_URL | redis://redis:6379 | .env (Docker internal) |
| JWT_SECRET | (generate one) | .env |
| JWT_ACCESS_TTL | 15m | .env |
| JWT_REFRESH_TTL | 168h | .env |
| P2P_THRESHOLD | 50 | .env (set to 2 for demo) |
| LOG_LEVEL | info | .env |
| LOG_FORMAT | text | .env |

Generate a JWT secret:
```bash
openssl rand -hex 32
```

---

## Quick Start (One Command)

```bash
git clone https://github.com/[username]/synapse.git
cd synapse
cp .env.example .env
# Edit .env: set JWT_SECRET
docker compose up --build
```

Wait for all services to be healthy (~30-60 seconds for ScyllaDB to initialize).

Open: http://localhost:5173

---

## Step-by-Step Setup

### 1. Clone and Configure

```bash
git clone https://github.com/[username]/synapse.git
cd synapse
cp .env.example .env
```

Edit `.env`:
```
JWT_SECRET=your_generated_secret_here
P2P_THRESHOLD=2  # Low threshold for demo
```

### 2. Start Infrastructure

```bash
docker compose up -d scylla redis
```

Wait for ScyllaDB to be ready:
```bash
docker compose exec scylla cqlsh -e "DESCRIBE KEYSPACES"
# Should list "synapse" after init script runs
```

If keyspace doesn't exist yet, run migration manually:
```bash
docker compose exec scylla cqlsh -f /docker-entrypoint-initdb.d/001_initial.cql
```

### 3. Start Backend

```bash
docker compose up -d api
```

Verify:
```bash
curl http://localhost:8080/health
# {"status":"ok"}
```

### 4. Start Frontend

```bash
docker compose up -d web
```

Verify: Open http://localhost:5173 — should see login page.

### 5. Seed Demo Data

```bash
docker compose exec api go run cmd/seed/main.go
```

Or if running Go locally:
```bash
SCYLLA_HOSTS=localhost:9042 SCYLLA_KEYSPACE=synapse go run cmd/seed/main.go
```

### 6. Demo

Login credentials:
- alice@demo.com / password123
- bob@demo.com / password123

Open two browser windows, log in as each user, and demonstrate:
1. Real-time messaging in the "engineering" channel
2. Collaborative document editing with live cursors
3. Conflict resolution on the seeded conflict scenario
4. P2P fallback (open a third tab to exceed threshold)

---

## Docker Compose Services

| Service | Image | Ports | Health Check |
|---------|-------|-------|-------------|
| scylla | scylladb/scylla:5.4 | 9042 | cqlsh query |
| redis | redis:7-alpine | 6379 | redis-cli ping |
| api | ./Dockerfile (Go) | 8080 | /health endpoint |
| web | ./Dockerfile.web (SvelteKit) | 5173 | HTTP check |

---

## Development Mode (Without Docker)

If you want to run frontend/backend outside Docker for faster iteration:

```bash
# Terminal 1: Infrastructure only
docker compose up -d scylla redis

# Terminal 2: Go backend
export $(cat .env | xargs)
export SCYLLA_HOSTS=localhost:9042
export REDIS_URL=redis://localhost:6379
go run cmd/synapse/main.go

# Terminal 3: SvelteKit
cd src
npm install
npm run dev
```

SvelteKit's vite config proxies `/api` and `/ws` to `localhost:8080`.

---

## Troubleshooting

**ScyllaDB won't start or takes too long:**
ScyllaDB needs ~30s to initialize. If it crashes, check memory — it wants at least 1GB RAM. On Mac, increase Docker Desktop memory to 4GB+.

```bash
docker compose logs scylla
```

**WebSocket connection refused:**
Verify the API is running and the WebSocket upgrade path is correct. Check CORS configuration allows the SvelteKit origin.

**"Keyspace synapse not found":**
Migration didn't run. Execute manually:
```bash
docker compose exec scylla cqlsh -f /docker-entrypoint-initdb.d/001_initial.cql
```

**P2P doesn't trigger:**
Check P2P_THRESHOLD in .env. For demo, set to 2. Open 3+ tabs with different users in the same document.

---

## Resetting Everything

```bash
docker compose down -v  # -v removes volumes (deletes all data)
docker compose up --build
docker compose exec api go run cmd/seed/main.go
```

---

## CI Pipeline

GitHub Actions runs on every push:
- `go test ./...` — all Go tests including CRDT fuzz (short mode)
- `go vet ./...` — static analysis
- `golangci-lint run` — linting
- `cd src && npm ci && npm run build` — SvelteKit builds
- `cd src && npm run lint` — ESLint

No deployment pipeline — this project runs locally via Docker Compose.
