CREATE KEYSPACE IF NOT EXISTS synapse
  WITH replication = {'class': 'SimpleStrategy', 'replication_factor': 1};

USE synapse;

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

CREATE TABLE IF NOT EXISTS messages (
  channel_id UUID,
  message_id timeuuid,
  user_id UUID,
  username text,
  content text,
  created_at timestamp,
  PRIMARY KEY (channel_id, message_id)
) WITH CLUSTERING ORDER BY (message_id DESC);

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

CREATE TABLE IF NOT EXISTS refresh_tokens (
  token_hash text PRIMARY KEY,
  user_id UUID,
  expires_at timestamp,
  created_at timestamp
);
