-- +goose Up
CREATE TABLE reviews (
  id BIGSERIAL PRIMARY KEY,
  gear_id BIGINT NOT NULL REFERENCES gears(id),
  user_id BIGINT NOT NULL REFERENCES users(id),
  author_name TEXT NOT NULL,
  rating BIGINT NOT NULL CHECK (rating BETWEEN 1 AND 5),
  comment TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (gear_id, user_id)
);
-- +goose Down
DROP TABLE reviews;
