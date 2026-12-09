-- name: CreateCategory :one
INSERT INTO categories (name, description) VALUES (sqlc.arg(name), sqlc.arg(description)) RETURNING *;

-- name: GetCategory :one
SELECT * FROM categories WHERE id = $1;

-- name: ListCategories :many
SELECT * FROM categories ORDER BY name;

-- name: UpdateCategory :one
UPDATE categories SET name = sqlc.arg(name), description = sqlc.arg(description)
WHERE id = sqlc.arg(id) RETURNING *;

-- name: DeleteCategory :one
DELETE FROM categories WHERE id = $1 RETURNING id;
