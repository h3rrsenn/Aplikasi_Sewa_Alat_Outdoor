-- name: CreateSession :one
INSERT INTO sessions (token_hash, user_id, expires_at)
VALUES (sqlc.arg(token_hash), sqlc.arg(user_id), sqlc.arg(expires_at))
RETURNING *;

-- name: GetActiveSession :one
SELECT * FROM sessions WHERE token_hash = $1 AND expires_at > now();

-- name: DeleteSession :execrows
DELETE FROM sessions WHERE token_hash = $1;

-- name: DeleteOtherSessions :exec
DELETE FROM sessions WHERE user_id = sqlc.arg(user_id) AND token_hash <> sqlc.arg(keep_hash);

-- name: DeleteAllSessions :exec
DELETE FROM sessions WHERE user_id = $1;

-- name: DeleteExpiredSessionsForUser :exec
DELETE FROM sessions WHERE user_id = $1 AND expires_at <= now();
