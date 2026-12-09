-- name: CreateGear :one
INSERT INTO gears (category_id, name, description, daily_price, stock)
VALUES (sqlc.arg(category_id), sqlc.arg(name), sqlc.arg(description), sqlc.arg(daily_price), sqlc.arg(stock))
RETURNING *;

-- name: GetGear :one
SELECT * FROM gears WHERE id = $1;

-- name: ListGears :many
SELECT * FROM gears
WHERE active = TRUE
  AND (sqlc.arg(category_id)::bigint = 0 OR category_id = sqlc.arg(category_id)::bigint)
  AND (sqlc.arg(q)::text = '' OR name ILIKE '%' || sqlc.arg(q)::text || '%')
ORDER BY id
LIMIT sqlc.arg(lim)::bigint OFFSET sqlc.arg(off)::bigint;

-- name: ListGearsByStatus :many
SELECT * FROM gears
WHERE sqlc.arg(status)::text = 'all'
   OR (sqlc.arg(status)::text = 'active' AND active)
   OR (sqlc.arg(status)::text = 'archived' AND NOT active)
ORDER BY id
LIMIT sqlc.arg(lim)::bigint OFFSET sqlc.arg(off)::bigint;

-- name: RestoreGear :one
UPDATE gears SET active = TRUE WHERE id = $1 AND active = FALSE RETURNING id;

-- name: UpdateGear :one
UPDATE gears
SET category_id = sqlc.arg(category_id), name = sqlc.arg(name), description = sqlc.arg(description),
    daily_price = sqlc.arg(daily_price), stock = sqlc.arg(stock)
WHERE id = sqlc.arg(id) AND active = TRUE
RETURNING *;

-- name: ArchiveGear :one
UPDATE gears SET active = FALSE WHERE id = $1 AND active = TRUE RETURNING id;

-- name: UpsertGearImage :exec
INSERT INTO gear_images (gear_id, content_type, data)
VALUES (sqlc.arg(gear_id), sqlc.arg(content_type), sqlc.arg(data))
ON CONFLICT (gear_id) DO UPDATE
SET content_type = EXCLUDED.content_type, data = EXCLUDED.data, updated_at = now();

-- name: BumpGearImageVersion :one
UPDATE gears SET image_version = image_version + 1 WHERE id = $1 RETURNING *;

-- name: ClearGearImageVersion :one
UPDATE gears SET image_version = 0 WHERE id = $1 RETURNING *;

-- name: GetGearImage :one
SELECT * FROM gear_images WHERE gear_id = $1;

-- name: DeleteGearImage :execrows
DELETE FROM gear_images WHERE gear_id = $1;
