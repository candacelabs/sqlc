-- name: SaveUser :one
INSERT INTO users VALUES (sqlc.arg(user_id), @user_name, sqlc.narg(nick))
RETURNING *;

-- name: FindUsers :many
SELECT sqlc.embed(u)
FROM users AS u
WHERE id IN (sqlc.slice(user_ids)) AND name <> sqlc.arg(excluded_name);

-- name: FindAgain :many
SELECT id FROM users WHERE id = sqlc.arg(user_id) OR id = sqlc.arg(user_id) OR id = ?;

-- name: FindNative :one
SELECT id FROM users WHERE id = $user_id;

-- name: KeepLiteral :one
SELECT $$sqlc.arg(no)$$ AS literal FROM users LIMIT 1;
