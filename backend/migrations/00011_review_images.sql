-- +goose Up
-- Review photos: up to 3 per review, stored like avatars (bytea, JPEG/PNG/WebP, at most 512 KiB each).
-- position is the slot (1..3); a deleted slot is reused by the next upload.
CREATE TABLE review_images (
  id BIGSERIAL PRIMARY KEY,
  review_id BIGINT NOT NULL REFERENCES reviews(id) ON DELETE CASCADE,
  position BIGINT NOT NULL CHECK (position BETWEEN 1 AND 3),
  content_type TEXT NOT NULL CHECK (content_type IN ('image/jpeg','image/png','image/webp')),
  data BYTEA NOT NULL CHECK (octet_length(data) BETWEEN 1 AND 524288),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (review_id, position)
);
-- +goose Down
DROP TABLE review_images;
