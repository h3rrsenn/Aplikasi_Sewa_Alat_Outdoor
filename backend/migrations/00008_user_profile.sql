-- +goose Up
ALTER TABLE users ADD COLUMN avatar_version BIGINT NOT NULL DEFAULT 0;
CREATE TABLE avatars (
  user_id BIGINT PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
  content_type TEXT NOT NULL CHECK (content_type IN ('image/jpeg','image/png','image/webp')),
  data BYTEA NOT NULL CHECK (octet_length(data) BETWEEN 1 AND 524288),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- +goose Down
DROP TABLE avatars;
ALTER TABLE users DROP COLUMN avatar_version;
