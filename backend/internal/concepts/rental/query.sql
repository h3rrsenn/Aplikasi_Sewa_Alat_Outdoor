-- name: CreateRental :one
INSERT INTO rentals (customer_id, start_date, end_date, total_price, pickup_time, notes)
VALUES (sqlc.arg(customer_id), sqlc.arg(start_date), sqlc.arg(end_date), sqlc.arg(total_price), sqlc.arg(pickup_time), sqlc.arg(notes))
RETURNING *;

-- name: AddRentalItem :one
INSERT INTO rental_items (rental_id, gear_id, gear_name, quantity, unit_price)
VALUES (sqlc.arg(rental_id), sqlc.arg(gear_id), sqlc.arg(gear_name), sqlc.arg(quantity), sqlc.arg(unit_price))
RETURNING *;

-- name: GetRental :one
SELECT * FROM rentals WHERE id = $1;

-- name: ListRentalItems :many
SELECT * FROM rental_items WHERE rental_id = $1 ORDER BY gear_id;

-- name: ListRentalsByCustomer :many
SELECT * FROM rentals WHERE customer_id = sqlc.arg(customer_id)
ORDER BY id DESC LIMIT sqlc.arg(lim)::bigint OFFSET sqlc.arg(off)::bigint;

-- name: ListRentals :many
SELECT * FROM rentals
WHERE (sqlc.arg(status)::text = '' OR status = sqlc.arg(status)::text)
ORDER BY id DESC LIMIT sqlc.arg(lim)::bigint OFFSET sqlc.arg(off)::bigint;

-- name: TransitionRental :one
UPDATE rentals SET status = sqlc.arg(to_status), status_changed_at = now()
WHERE id = sqlc.arg(id) AND status = sqlc.arg(from_status)
RETURNING *;

-- name: ListStaleApproved :many
SELECT id FROM rentals
WHERE status = 'approved' AND status_changed_at < sqlc.arg(cutoff)::timestamptz
ORDER BY id LIMIT 1000;

-- name: ReservedQuantity :one
SELECT COALESCE(SUM(ri.quantity), 0)::bigint AS reserved
FROM rental_items ri
JOIN rentals r ON r.id = ri.rental_id
WHERE ri.gear_id = sqlc.arg(gear_id)
  AND r.status IN ('pending', 'approved', 'picked_up')
  AND r.start_date <= sqlc.arg(end_date)::date
  AND r.end_date >= sqlc.arg(start_date)::date;

-- name: HasReturnedGear :one
SELECT EXISTS (
  SELECT 1 FROM rentals r JOIN rental_items ri ON ri.rental_id = r.id
  WHERE r.customer_id = sqlc.arg(customer_id) AND ri.gear_id = sqlc.arg(gear_id) AND r.status = 'returned'
) AS has;
