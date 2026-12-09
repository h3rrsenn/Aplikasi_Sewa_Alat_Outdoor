-- +goose Up
-- One photo per gear, stored in PostgreSQL like profile pictures. image_version is 0 when the gear has
-- no photo; otherwise it grows on every upload and doubles as the cache buster in the image URL.
ALTER TABLE gears ADD COLUMN image_version BIGINT NOT NULL DEFAULT 0;
CREATE TABLE gear_images (
  gear_id BIGINT PRIMARY KEY REFERENCES gears(id) ON DELETE CASCADE,
  content_type TEXT NOT NULL CHECK (content_type IN ('image/jpeg','image/png','image/webp')),
  data BYTEA NOT NULL CHECK (octet_length(data) BETWEEN 1 AND 524288),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- +goose Down
DROP TABLE gear_images;
ALTER TABLE gears DROP COLUMN image_version;
