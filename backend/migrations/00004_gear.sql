-- +goose Up
CREATE TABLE gears (
  id BIGSERIAL PRIMARY KEY,
  category_id BIGINT NOT NULL REFERENCES categories(id),
  name TEXT NOT NULL,
  description TEXT NOT NULL DEFAULT '',
  daily_price BIGINT NOT NULL CHECK (daily_price >= 0),
  stock BIGINT NOT NULL CHECK (stock >= 0),
  active BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX gears_category_idx ON gears(category_id);
-- +goose Down
DROP TABLE gears;
