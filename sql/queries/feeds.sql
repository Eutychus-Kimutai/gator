-- name: AddFeed :one
INSERT INTO feeds (id, created_at, updated_at, name, url, user_id)
VALUES (
    $1,
    $2,
    $3,
    $4,
    $5,
    $6
)
RETURNING *;

-- name: GetFeed :many
SELECT feeds.id, feeds.name, feeds.url, users.user_name 
FROM feeds
INNER JOIN users ON feeds.user_id = users.id
;

-- name: MarkFeedFetched :one
UPDATE feeds
SET  last_fetched_at = NOW(), updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: GetNextFeedToFetch :one
SELECT url, id FROM  feeds
ORDER BY last_fetched_at NULLS FIRST
LIMIT 1;
