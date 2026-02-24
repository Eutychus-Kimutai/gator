-- name: CreateFeedFollow :one
WITH inserted_feeds_follow  AS (
    INSERT INTO feed_follows(id, created_at, updated_at, user_id, feed_id)
    VALUES (
        $1,
        $2,
        $3,
        $4,
        $5
)
    RETURNING *
)
SELECT 
    inserted_feeds_follow.*,
    feeds.name AS feed_name,
    users.user_name
FROM inserted_feeds_follow
INNER JOIN users ON users.id = inserted_feeds_follow.user_id
INNER JOIN feeds ON feeds.id = inserted_feeds_follow.feed_id;

-- name: GetFeedFollowsForUser :many 
SELECT feed_follows.id, feeds.name AS feed_name, users.user_name
FROM feed_follows
INNER JOIN users ON users.id = feed_follows.user_id
INNER JOIN feeds on feeds.id = feed_follows.feed_id
WHERE feed_follows.user_id = $1;

-- name: DeleteFeedFollow :exec
DELETE FROM feed_follows
WHERE user_id = $1 AND 
feed_id = $2;
