-- name: CreateFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, name, url, user_id)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;
