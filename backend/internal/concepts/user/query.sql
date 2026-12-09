-- name: CreateUser :one
INSERT INTO users (email, name, password_hash, role)
VALUES (sqlc.arg(email), sqlc.arg(name), sqlc.arg(password_hash), sqlc.arg(role))
RETURNING *;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: ListUsers :many
SELECT * FROM users ORDER BY id LIMIT sqlc.arg(lim)::bigint OFFSET sqlc.arg(off)::bigint;

-- name: UpdateUserRole :one
UPDATE users SET role = sqlc.arg(role) WHERE id = sqlc.arg(id) RETURNING *;

-- name: UpdateUserName :one
UPDATE users SET name = sqlc.arg(name) WHERE id = sqlc.arg(id) RETURNING *;

-- name: UpdateUserEmail :one
UPDATE users SET email = sqlc.arg(email) WHERE id = sqlc.arg(id) RETURNING *;

-- name: UpdateUserPassword :execrows
UPDATE users SET password_hash = sqlc.arg(password_hash) WHERE id = sqlc.arg(id);

-- name: UpsertAvatar :exec
INSERT INTO avatars (user_id, content_type, data)
VALUES (sqlc.arg(user_id), sqlc.arg(content_type), sqlc.arg(data))
ON CONFLICT (user_id) DO UPDATE
SET content_type = EXCLUDED.content_type, data = EXCLUDED.data, updated_at = now();

-- name: BumpAvatarVersion :one
UPDATE users SET avatar_version = avatar_version + 1 WHERE id = $1 RETURNING *;

-- name: ClearAvatarVersion :one
UPDATE users SET avatar_version = 0 WHERE id = $1 RETURNING *;

-- name: GetAvatar :one
SELECT * FROM avatars WHERE user_id = $1;

-- name: DeleteAvatar :execrows
DELETE FROM avatars WHERE user_id = $1;
