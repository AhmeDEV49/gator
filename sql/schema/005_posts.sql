-- +goose Up
CREATE TABLE posts (
    id UUID primary key,
    title TEXT,
    url TEXT unique,
    description TEXT,
    published_at TIMESTAMP,
    feed_id UUID references feeds (id),
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);

-- +goose Down
DROP TABLE posts;