package user

const getUser = `-- name: GetUser :one
SELECT id, name FROM users WHERE id = $1`

const updateUser = `-- name: UpdateUser :exec
UPDATE users SET name = $2 WHERE id = $1`
