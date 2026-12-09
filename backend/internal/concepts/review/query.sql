-- name: CreateReview :one
INSERT INTO reviews (gear_id, user_id, author_name, rating, comment)
VALUES (sqlc.arg(gear_id), sqlc.arg(user_id), sqlc.arg(author_name), sqlc.arg(rating), sqlc.arg(comment))
RETURNING *;

-- name: GetReview :one
SELECT * FROM reviews WHERE id = $1;

-- name: ListReviewsByGear :many
SELECT * FROM reviews WHERE gear_id = sqlc.arg(gear_id)
ORDER BY created_at DESC LIMIT sqlc.arg(lim)::bigint OFFSET sqlc.arg(off)::bigint;

-- name: DeleteReview :one
DELETE FROM reviews WHERE id = $1 RETURNING id;

-- name: AddReviewImage :one
-- position is a free slot (1..3) chosen by the service; UNIQUE (review_id, position) guards races.
INSERT INTO review_images (review_id, position, content_type, data)
VALUES (sqlc.arg(review_id), sqlc.arg(position), sqlc.arg(content_type), sqlc.arg(data))
RETURNING id, review_id, position, content_type, created_at;

-- name: ListReviewImages :many
-- Metadata only (never the bytes), for many reviews at once.
SELECT id, review_id, position, content_type, created_at
FROM review_images
WHERE review_id = ANY(sqlc.arg(review_ids)::bigint[])
ORDER BY review_id, position;

-- name: GetReviewImage :one
SELECT * FROM review_images WHERE id = sqlc.arg(id) AND review_id = sqlc.arg(review_id);

-- name: DeleteReviewImage :execrows
DELETE FROM review_images WHERE id = sqlc.arg(id) AND review_id = sqlc.arg(review_id);
