-- +goose Up
-- QRIS: the dynamic QR payload (with the exact amount) is stored so the customer can reopen the QR code.
ALTER TABLE payments ADD COLUMN qris_payload TEXT NOT NULL DEFAULT '';
ALTER TABLE payments DROP CONSTRAINT IF EXISTS payments_method_check;
ALTER TABLE payments ADD CONSTRAINT payments_method_check
  CHECK (method IN ('transfer','ewallet','cash','qris'));
-- +goose Down
UPDATE payments SET method = 'transfer' WHERE method = 'qris';
ALTER TABLE payments DROP CONSTRAINT IF EXISTS payments_method_check;
ALTER TABLE payments ADD CONSTRAINT payments_method_check
  CHECK (method IN ('transfer','ewallet','cash'));
ALTER TABLE payments DROP COLUMN qris_payload;
