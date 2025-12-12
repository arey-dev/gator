-- +goose up
CREATE TABLE posts (
  id SERIAL PRIMARY KEY,
  title VARCHAR(255) NOT NULL, 
  url VARCHAR NOT NULL UNIQUE,
  description VARCHAR,
  published_at TIMESTAMP,
  feed_id uuid NOT NULL,
  created_at TIMESTAMP NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMP NOT NULL DEFAULT NOW(),

  CONSTRAINT fk_feeds
  FOREIGN KEY (feed_id)
  REFERENCES feeds(id)
);

-- +goose down
DROP TABLE posts;
