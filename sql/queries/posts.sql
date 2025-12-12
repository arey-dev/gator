-- name: CreatePost :one
INSERT INTO posts (
  title,
  url,
  description,
  published_at,
  feed_id
) VALUES ( 
  $1,
  $2,
  $3,
  $4,
  $5
)
RETURNING *;

-- name: GetPostsForUser :many
SELECT posts.* from posts
INNER JOIN feeds on posts.feed_id = feeds.id
WHERE feeds.user_id = $1
ORDER BY published_at DESC
LIMIT $2;

