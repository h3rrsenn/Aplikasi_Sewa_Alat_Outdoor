-- +goose Up
CREATE TABLE payments (
  id BIGSERIAL PRIMARY KEY,
  rental_id BIGINT NOT NULL UNIQUE REFERENCES rentals(id),
  amount BIGINT NOT NULL CHECK (amount >= 0),
  method TEXT NOT NULL CHECK (method IN ('transfer','ewallet','cash')),
  status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','paid','refunded')),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- +goose Down
DROP TABLE payments;
