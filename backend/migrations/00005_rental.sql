-- +goose Up
CREATE TABLE rentals (
  id BIGSERIAL PRIMARY KEY,
  customer_id BIGINT NOT NULL REFERENCES users(id),
  start_date DATE NOT NULL,
  end_date DATE NOT NULL,
  status TEXT NOT NULL DEFAULT 'pending'
    CHECK (status IN ('pending','approved','rejected','picked_up','returned','cancelled')),
  total_price BIGINT NOT NULL CHECK (total_price >= 0),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (end_date >= start_date)
);
CREATE INDEX rentals_customer_idx ON rentals(customer_id);
CREATE INDEX rentals_status_idx ON rentals(status);
-- many-to-many: rentals <-> gears
CREATE TABLE rental_items (
  rental_id BIGINT NOT NULL REFERENCES rentals(id) ON DELETE CASCADE,
  gear_id BIGINT NOT NULL REFERENCES gears(id),
  gear_name TEXT NOT NULL,
  quantity BIGINT NOT NULL CHECK (quantity > 0),
  unit_price BIGINT NOT NULL CHECK (unit_price >= 0),
  PRIMARY KEY (rental_id, gear_id)
);
CREATE INDEX rental_items_gear_idx ON rental_items(gear_id);
-- +goose Down
DROP TABLE rental_items;
DROP TABLE rentals;
