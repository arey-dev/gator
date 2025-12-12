-- name: CreateFeed :one
INSERT INTO feeds(
  name,
  url,
  user_id
)
VALUES (
  $1,
  $2,
  $3
)
RETURNING *;

-- name: DeleteFeeds :exec
DELETE FROM feeds;

-- name: GetFeedsWithUser :many
SELECT feeds.name, feeds.url, users.name as user FROM feeds
INNER JOIN users
ON feeds.user_id = users.id;

-- name: GetFeed :one
SELECT * from feeds
WHERE url = $1;

-- name: MarkFeedFetched :exec
UPDATE feeds
SET 
  last_fetched_at = NOW(),
  updated_at = NOW()
WHERE id = $1;

-- name: GetNextFeedToFetch :one
SELECT * from feeds
ORDER BY last_fetched_at ASC NULLS FIRST
LIMIT 1;
