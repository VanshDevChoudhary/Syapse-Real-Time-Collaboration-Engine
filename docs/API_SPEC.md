# API Specification

## Project: Synapse — Real-Time Collaboration Engine
## Base URL: /api/v1
## Authentication: JWT Bearer Token
## Date: March 10, 2026

---

## Authentication

- **Method:** JWT Bearer token in Authorization header
- **Header:** `Authorization: Bearer <access_token>`
- **WebSocket auth:** Token passed as query parameter: `/ws?token=<access_token>`
- **Token refresh:** Use refresh token to get new access token before expiry
- **Unauthenticated routes:** POST /auth/register, POST /auth/login

## Error Response Format

```json
{
  "error": {
    "code": "UNAUTHORIZED",
    "message": "Invalid or expired token"
  }
}
```

## Standard Error Codes

| HTTP Status | Code | Meaning |
|-------------|------|---------|
| 400 | BAD_REQUEST | Invalid input / validation failure |
| 401 | UNAUTHORIZED | Missing or invalid token |
| 403 | FORBIDDEN | Valid token but insufficient permissions |
| 404 | NOT_FOUND | Resource does not exist |
| 409 | CONFLICT | Duplicate resource (e.g., email taken) |
| 422 | UNPROCESSABLE | Semantic error (e.g., resolving already-resolved conflict) |
| 500 | INTERNAL_ERROR | Server error |

---

## Endpoints

### Auth

#### POST /api/v1/auth/register
**Purpose:** Create a new user account
**Auth required:** No

**Request:**
```json
{
  "email": "string — valid email",
  "username": "string — 3-30 chars, alphanumeric + underscores",
  "password": "string — min 8 chars"
}
```

**Response (201):**
```json
{
  "data": {
    "user": {
      "id": "uuid",
      "email": "string",
      "username": "string",
      "created_at": "ISO8601"
    },
    "access_token": "string",
    "refresh_token": "string"
  }
}
```

**Errors:**
| Condition | Status | Code |
|-----------|--------|------|
| Email already exists | 409 | EMAIL_TAKEN |
| Invalid email format | 400 | BAD_REQUEST |
| Password too short | 400 | BAD_REQUEST |

---

#### POST /api/v1/auth/login
**Purpose:** Authenticate and get tokens
**Auth required:** No

**Request:**
```json
{
  "email": "string",
  "password": "string"
}
```

**Response (200):**
```json
{
  "data": {
    "user": {
      "id": "uuid",
      "email": "string",
      "username": "string"
    },
    "access_token": "string",
    "refresh_token": "string"
  }
}
```

**Errors:**
| Condition | Status | Code |
|-----------|--------|------|
| Wrong email or password | 401 | INVALID_CREDENTIALS |

---

#### POST /api/v1/auth/refresh
**Purpose:** Get new access token using refresh token
**Auth required:** No (uses refresh token in body)

**Request:**
```json
{
  "refresh_token": "string"
}
```

**Response (200):**
```json
{
  "data": {
    "access_token": "string",
    "refresh_token": "string"
  }
}
```

**Errors:**
| Condition | Status | Code |
|-----------|--------|------|
| Invalid/expired refresh token | 401 | INVALID_REFRESH_TOKEN |

---

### Channels

#### GET /api/v1/channels
**Purpose:** List channels the user belongs to
**Auth required:** Yes

**Response (200):**
```json
{
  "data": {
    "channels": [
      {
        "id": "uuid",
        "name": "string",
        "description": "string | null",
        "role": "owner | member",
        "joined_at": "ISO8601"
      }
    ]
  }
}
```

---

#### POST /api/v1/channels
**Purpose:** Create a new channel
**Auth required:** Yes

**Request:**
```json
{
  "name": "string — 1-100 chars",
  "description": "string | null"
}
```

**Response (201):**
```json
{
  "data": {
    "channel": {
      "id": "uuid",
      "name": "string",
      "description": "string | null",
      "created_by": "uuid",
      "created_at": "ISO8601"
    }
  }
}
```

---

#### POST /api/v1/channels/:id/join
**Purpose:** Join an existing channel
**Auth required:** Yes

**Response (200):**
```json
{
  "data": {
    "joined": true,
    "channel_id": "uuid"
  }
}
```

---

#### GET /api/v1/channels/:id/messages
**Purpose:** Get message history for a channel (paginated)
**Auth required:** Yes

**Query params:**
- `limit` — int, default 50, max 100
- `before` — timeuuid, for cursor-based pagination

**Response (200):**
```json
{
  "data": {
    "messages": [
      {
        "message_id": "timeuuid",
        "user_id": "uuid",
        "username": "string",
        "content": "string",
        "created_at": "ISO8601"
      }
    ],
    "has_more": true,
    "next_cursor": "timeuuid | null"
  }
}
```

---

#### GET /api/v1/channels/:id/members
**Purpose:** List channel members
**Auth required:** Yes

**Response (200):**
```json
{
  "data": {
    "members": [
      {
        "user_id": "uuid",
        "username": "string",
        "role": "owner | member",
        "joined_at": "ISO8601"
      }
    ]
  }
}
```

---

### Documents

#### POST /api/v1/documents
**Purpose:** Create a new document in a channel
**Auth required:** Yes

**Request:**
```json
{
  "title": "string — 1-200 chars",
  "channel_id": "uuid"
}
```

**Response (201):**
```json
{
  "data": {
    "document": {
      "id": "uuid",
      "title": "string",
      "channel_id": "uuid",
      "version": 0,
      "blocks": [],
      "created_at": "ISO8601"
    }
  }
}
```

---

#### GET /api/v1/documents/:id
**Purpose:** Get document with all blocks
**Auth required:** Yes

**Response (200):**
```json
{
  "data": {
    "document": {
      "id": "uuid",
      "title": "string",
      "channel_id": "uuid",
      "version": 42,
      "blocks": [
        {
          "block_id": "uuid",
          "type": "paragraph | heading | list | code",
          "content": "JSON string — block data",
          "position": 0,
          "version": 3
        }
      ],
      "conflicts": [
        {
          "conflict_id": "uuid",
          "block_id": "uuid",
          "version_a": "JSON — your version",
          "version_b": "JSON — their version",
          "created_at": "ISO8601"
        }
      ],
      "created_at": "ISO8601",
      "updated_at": "ISO8601"
    }
  }
}
```

---

#### GET /api/v1/documents/:id/operations
**Purpose:** Get operation log for a document (for debugging/replay)
**Auth required:** Yes

**Query params:**
- `since_version` — int, return ops after this version
- `limit` — int, default 100

**Response (200):**
```json
{
  "data": {
    "operations": [
      {
        "operation_id": "timeuuid",
        "user_id": "uuid",
        "op_type": "insert_block | delete_block | update_block | move_block",
        "op_data": "JSON — operation payload",
        "vector_clock": "JSON",
        "server_version": 42,
        "created_at": "ISO8601"
      }
    ]
  }
}
```

---

#### POST /api/v1/documents/:id/conflicts/:cid/resolve
**Purpose:** Resolve a conflict marker
**Auth required:** Yes

**Request:**
```json
{
  "resolution": "keep_a | keep_b | custom",
  "custom_content": "JSON | null — required if resolution is 'custom'"
}
```

**Response (200):**
```json
{
  "data": {
    "resolved": true,
    "conflict_id": "uuid",
    "applied_version": "JSON — the block content that was applied"
  }
}
```

**Errors:**
| Condition | Status | Code |
|-----------|--------|------|
| Conflict already resolved | 422 | ALREADY_RESOLVED |
| Conflict not found | 404 | NOT_FOUND |

---

## WebSocket Protocol

### Connection

```
GET /ws?token=<access_token>
Upgrade: websocket
```

All messages are JSON with a `type` field and optional `payload`.

### Message Format

```json
{
  "type": "string",
  "payload": {}
}
```

### Client → Server Messages

| Type | Payload | Description |
|------|---------|-------------|
| `channel:join` | `{ channel_id }` | Join channel room |
| `channel:leave` | `{ channel_id }` | Leave channel room |
| `channel:message` | `{ channel_id, content }` | Send message |
| `channel:typing` | `{ channel_id, typing: bool }` | Typing indicator |
| `document:join` | `{ document_id }` | Join document editing session |
| `document:leave` | `{ document_id }` | Leave document session |
| `document:operation` | `{ document_id, op_type, op_data, vector_clock }` | Send edit operation |
| `presence:update` | `{ room_id, cursor, selection, status, clock }` | Update presence state |
| `webrtc:offer` | `{ target_user_id, sdp }` | WebRTC SDP offer |
| `webrtc:answer` | `{ target_user_id, sdp }` | WebRTC SDP answer |
| `webrtc:ice` | `{ target_user_id, candidate }` | ICE candidate |

### Server → Client Messages

| Type | Payload | Description |
|------|---------|-------------|
| `channel:message` | `{ message_id, user_id, username, content, created_at }` | Broadcast message |
| `channel:typing` | `{ channel_id, user_id, username, typing }` | Typing broadcast |
| `document:operation` | `{ document_id, operation_id, user_id, op_type, op_data, server_version }` | Broadcast operation |
| `document:conflict` | `{ document_id, conflict }` | Conflict notification |
| `presence:state` | `{ room_id, users: { user_id: presence_state } }` | Merged presence for room |
| `system:negotiate-p2p` | `{ room_id, peers: [user_ids] }` | Signal to begin P2P negotiation |
| `webrtc:offer` | `{ from_user_id, sdp }` | Relayed SDP offer |
| `webrtc:answer` | `{ from_user_id, sdp }` | Relayed SDP answer |
| `webrtc:ice` | `{ from_user_id, candidate }` | Relayed ICE candidate |
| `system:error` | `{ code, message }` | Error notification |
