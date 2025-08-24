-- name: GetApps :many
SELECT * FROM apps ORDER BY created_at DESC;

-- name: GetApp :one
SELECT * FROM apps WHERE id = $1;

-- name: CreateApp :one
INSERT INTO apps (name, idea, repo, status, completion_percent, tags, notes)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateApp :one
UPDATE apps 
SET name = $2, idea = $3, repo = $4, status = $5, completion_percent = $6, tags = $7, notes = $8, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteApp :exec
DELETE FROM apps WHERE id = $1;

-- name: GetAppsByStatus :many
SELECT * FROM apps WHERE status = $1 ORDER BY created_at DESC;
