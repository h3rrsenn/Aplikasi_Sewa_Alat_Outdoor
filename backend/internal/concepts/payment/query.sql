-- name: CreatePayment :one
INSERT INTO payments (rental_id, amount, method, qris_payload)
VALUES (sqlc.arg(rental_id), sqlc.arg(amount), sqlc.arg(method), sqlc.arg(qris_payload))
RETURNING *;

-- name: GetPaymentByRental :one
SELECT * FROM payments WHERE rental_id = $1;

-- name: TransitionPayment :one
UPDATE payments SET status = sqlc.arg(to_status)
WHERE rental_id = sqlc.arg(rental_id) AND status = sqlc.arg(from_status)
RETURNING *;
