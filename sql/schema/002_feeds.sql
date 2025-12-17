-- +goose Up
CREATE TABLE feeds(
    id UUID PRIMARY KEY,
    name TEXT,
    URL TEXT,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    user_id UUID REFERENCES users (id) ON DELETE CASCADE,
    CONSTRAINT user_url UNIQUE (url)
);

-- +goose Down
DROP TABLE feeds;
