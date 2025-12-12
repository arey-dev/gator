-- +goose up
ALTER TABLE posts
ALTER COLUMN published_at SET NOT NULL;

-- +goose down
ALTER TABLE posts
ALTER COLUMN published_at SET NULL;
