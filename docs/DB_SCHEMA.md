# Database Schema

## Project: Synapse — Real-Time Collaboration Engine
## Database: ScyllaDB (Cassandra-compatible)
## Driver: gocql (Go)
## Date: March 10, 2026

---

## Entity Relationship Overview

```
[User] 1──→ N [ChannelMember] N ←──1 [Channel]
                                      │
                              1───────┤
                              ↓       ↓
                          [Message] [Document]
                           (time-     │
                            series)   ├──→ N [DocumentBlock]
                                      ├──→ N [DocumentOperation]
                                      └──→ N [ConflictMarker]
```

Note: ScyllaDB is a wide-column store. No JOINs. Data is denormalized by access pattern. Each table is designed around a specific query.

---

## Models

### User
**Purpose:** User accounts. Queried by email (login) and by id (everything else).

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK | Generated server-side |
| email | text | Unique (via separate lookup table) | Login identifier |
| username | text | Not null | Display name |
| password_hash | text | Not null | bcrypt |
| avatar_url | text | Nullable | URL or empty |
| created_at | timestamp | Not null | |

**Indexes:** Separate `users_by_email` table for email lookup (ScyllaDB pattern).

### Channel
**Purpose:** Collaboration spaces containing messages and documents.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK | |
| name | text | Not null | |
| description | text | Nullable | |
| created_by | UUID | Not null | FK to User (application-enforced) |
| created_at | timestamp | Not null | |
| updated_at | timestamp | Not null | |

### ChannelMember
**Purpose:** Track which users belong to which channels. Query: "list members of channel" and "list channels for user".

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| channel_id | UUID | Partition key | |
| user_id | UUID | Clustering key | |
| username | text | Not null | Denormalized for display |
| role | text | Not null | 'owner' or 'member' |
| joined_at | timestamp | Not null | |

**Reverse lookup table:** `channels_by_user` (partition: user_id, clustering: channel_id) for "my channels" query.

### Message
**Purpose:** Channel messages. Time-series data partitioned by channel.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| channel_id | UUID | Partition key | All messages for a channel in one partition |
| message_id | timeuuid | Clustering key (DESC) | Time-ordered, newest first |
| user_id | UUID | Not null | |
| username | text | Not null | Denormalized |
| content | text | Not null | Message body |
| created_at | timestamp | Not null | Extracted from timeuuid |

**Clustering order:** DESC on message_id for efficient "latest messages" reads.

### Document
**Purpose:** Collaborative documents within channels.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| id | UUID | PK | |
| title | text | Not null | |
| channel_id | UUID | Not null | Parent channel |
| created_by | UUID | Not null | |
| version | int | Not null | Incremented on each operation applied |
| created_at | timestamp | Not null | |
| updated_at | timestamp | Not null | |

**Lookup table:** `documents_by_channel` (partition: channel_id, clustering: created_at DESC).

### DocumentBlock
**Purpose:** Individual blocks within a document. The document's content.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| document_id | UUID | Partition key | |
| block_id | UUID | Clustering key | Stable ID across edits |
| type | text | Not null | 'paragraph', 'heading', 'list', 'code' |
| content | text | Not null | JSON string with block-specific data |
| position | int | Not null | Order within document |
| version | int | Not null | Block-level version counter |
| updated_by | UUID | Nullable | Last editor |
| updated_at | timestamp | Not null | |

### DocumentOperation
**Purpose:** Append-only operation log for OT. Every edit is recorded.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| document_id | UUID | Partition key | |
| operation_id | timeuuid | Clustering key (ASC) | Time-ordered |
| user_id | UUID | Not null | Who made this edit |
| op_type | text | Not null | 'insert_block', 'delete_block', 'update_block', 'move_block' |
| op_data | text | Not null | JSON: operation payload |
| vector_clock | text | Not null | JSON: vector clock at time of operation |
| server_version | int | Not null | Document version after applying this op |
| created_at | timestamp | Not null | |

### ConflictMarker
**Purpose:** Unresolved conflicts from OT merging.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| document_id | UUID | Partition key | |
| conflict_id | UUID | Clustering key | |
| block_id | UUID | Not null | The conflicting block |
| version_a | text | Not null | JSON: "your" version of the block |
| version_b | text | Not null | JSON: "their" version of the block |
| user_a | UUID | Not null | Who made version A |
| user_b | UUID | Not null | Who made version B |
| resolved | boolean | Not null | Default false |
| resolved_by | UUID | Nullable | |
| resolution | text | Nullable | JSON: the chosen resolution |
| created_at | timestamp | Not null | |

### RefreshToken
**Purpose:** Store hashed refresh tokens for JWT auth.

| Field | Type | Constraints | Notes |
|-------|------|-------------|-------|
| token_hash | text | PK | SHA-256 hash of the refresh token |
| user_id | UUID | Not null | |
| expires_at | timestamp | Not null | TTL-based expiry |
| created_at | timestamp | Not null | |

Uses ScyllaDB TTL: `INSERT ... USING TTL 604800` (7 days).

---

## CQL Schema (Ready to Copy)

```cql
-- Copy into db/migrations/001_initial.cql

CREATE KEYSPACE IF NOT EXISTS synapse
  WITH replication = {'class': 'SimpleStrategy', 'replication_factor': 1};

USE synapse;

-- Users
CREATE TABLE IF NOT EXISTS users (
  id UUID PRIMARY KEY,
  email text,
  username text,
  password_hash text,
  avatar_url text,
  created_at timestamp
);

CREATE TABLE IF NOT EXISTS users_by_email (
  email text PRIMARY KEY,
  user_id UUID
);

-- Channels
CREATE TABLE IF NOT EXISTS channels (
  id UUID PRIMARY KEY,
  name text,
  description text,
  created_by UUID,
  created_at timestamp,
  updated_at timestamp
);

CREATE TABLE IF NOT EXISTS channel_members (
  channel_id UUID,
  user_id UUID,
  username text,
  role text,
  joined_at timestamp,
  PRIMARY KEY (channel_id, user_id)
);

CREATE TABLE IF NOT EXISTS channels_by_user (
  user_id UUID,
  channel_id UUID,
  channel_name text,
  joined_at timestamp,
  PRIMARY KEY (user_id, channel_id)
);

-- Messages (time-series, partitioned by channel)
CREATE TABLE IF NOT EXISTS messages (
  channel_id UUID,
  message_id timeuuid,
  user_id UUID,
  username text,
  content text,
  created_at timestamp,
  PRIMARY KEY (channel_id, message_id)
) WITH CLUSTERING ORDER BY (message_id DESC);

-- Documents
CREATE TABLE IF NOT EXISTS documents (
  id UUID PRIMARY KEY,
  title text,
  channel_id UUID,
  created_by UUID,
  version int,
  created_at timestamp,
  updated_at timestamp
);

CREATE TABLE IF NOT EXISTS documents_by_channel (
  channel_id UUID,
  document_id UUID,
  title text,
  created_at timestamp,
  PRIMARY KEY (channel_id, created_at)
) WITH CLUSTERING ORDER BY (created_at DESC);

-- Document blocks
CREATE TABLE IF NOT EXISTS document_blocks (
  document_id UUID,
  block_id UUID,
  type text,
  content text,
  position int,
  version int,
  updated_by UUID,
  updated_at timestamp,
  PRIMARY KEY (document_id, block_id)
);

-- Operation log (append-only)
CREATE TABLE IF NOT EXISTS document_operations (
  document_id UUID,
  operation_id timeuuid,
  user_id UUID,
  op_type text,
  op_data text,
  vector_clock text,
  server_version int,
  created_at timestamp,
  PRIMARY KEY (document_id, operation_id)
) WITH CLUSTERING ORDER BY (operation_id ASC);

-- Conflict markers
CREATE TABLE IF NOT EXISTS conflict_markers (
  document_id UUID,
  conflict_id UUID,
  block_id UUID,
  version_a text,
  version_b text,
  user_a UUID,
  user_b UUID,
  resolved boolean,
  resolved_by UUID,
  resolution text,
  created_at timestamp,
  PRIMARY KEY (document_id, conflict_id)
);

-- Refresh tokens (with TTL)
CREATE TABLE IF NOT EXISTS refresh_tokens (
  token_hash text PRIMARY KEY,
  user_id UUID,
  expires_at timestamp,
  created_at timestamp
);
```

---

## Seed Data

```cql
-- db/seed.cql
-- Run after migrations to populate demo data

USE synapse;

-- Demo users (passwords are bcrypt of "password123")
INSERT INTO users (id, email, username, password_hash, avatar_url, created_at)
VALUES (uuid(), 'alice@demo.com', 'alice', '$2a$12$LJ3m4ys9YMzHT1FO/V.Y8.KjGOCkZF4XnQE1qK9fBmG8xY1xQ0HO', null, toTimestamp(now()));

INSERT INTO users (id, email, username, password_hash, avatar_url, created_at)
VALUES (uuid(), 'bob@demo.com', 'bob', '$2a$12$LJ3m4ys9YMzHT1FO/V.Y8.KjGOCkZF4XnQE1qK9fBmG8xY1xQ0HO', null, toTimestamp(now()));

-- Note: Channel and document seeding done via Go seed script
-- because it needs to set up proper UUIDs, memberships, and
-- demo conflict scenarios programmatically.
```

---

## Redis Data Structures

Redis is used for ephemeral data only. No persistence required.

```
# Presence (hash per room)
presence:{room_type}:{room_id}  →  {
  user_id: JSON(presence_state)  # cursor, selection, status, clock
}
TTL: 30 seconds (auto-expire stale presence)

# Typing indicators (set per channel)
typing:{channel_id}  →  SET of user_ids
TTL: 5 seconds per entry

# Pub/Sub channels (for multi-node, future use)
channel:messages:{channel_id}   — message broadcasts
channel:presence:{room_id}      — presence updates
channel:system                  — system-wide events
```
