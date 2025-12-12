-- +goose up
CREATE TABLE feed_follows (
  id SERIAL PRIMARY KEY,
  user_id UUID NOT NULL,
  feed_id UUID NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

  CONSTRAINT fk_users
  FOREIGN KEY (user_id)
  REFERENCES users(id)
  ON DELETE CASCADE,

  CONSTRAINT fk_feeds
  FOREIGN KEY (feed_id)
  REFERENCES feeds(id)
  ON DELETE CASCADE,

  CONSTRAINT feed_follows_user_id_feed_id_unique UNIQUE (user_id, feed_id)
);

CREATE INDEX fk_feed_follows_user_id on feed_follows (user_id);

CREATE INDEX fk_feed_follows_feed_id on feed_follows (feed_id);

-- +goose down
DROP TABLE feed_follows;
DROP INDEX feed_follows_user_id_forein;
DROP INDEX feed_follows_feed_id_foreign;
