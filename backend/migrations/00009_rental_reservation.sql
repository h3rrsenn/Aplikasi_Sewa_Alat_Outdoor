-- +goose Up
-- Reservation details: when the customer will collect the gear, an optional note for the
-- warehouse, and when the status last changed (an approved reservation must be paid within a window).
ALTER TABLE rentals ADD COLUMN pickup_time TEXT NOT NULL DEFAULT '09:00'
  CHECK (pickup_time ~ '^([01][0-9]|2[0-3]):[0-5][0-9]$');
ALTER TABLE rentals ADD COLUMN notes TEXT NOT NULL DEFAULT ''
  CHECK (char_length(notes) <= 300);
ALTER TABLE rentals ADD COLUMN status_changed_at TIMESTAMPTZ NOT NULL DEFAULT now();
CREATE INDEX rentals_status_changed_idx ON rentals(status, status_changed_at);
-- +goose Down
DROP INDEX rentals_status_changed_idx;
ALTER TABLE rentals DROP COLUMN status_changed_at;
ALTER TABLE rentals DROP COLUMN notes;
ALTER TABLE rentals DROP COLUMN pickup_time;
