-- +goose Up
CREATE TABLE posts (
    id UUID PRIMARY KEY,
    title TEXT,
    url TEXT UNIQUE,
    description TEXT,
    published_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    feed_id UUID NOT NULL,
    FOREIGN KEY (feed_id) REFERENCES feeds(id)
);


-- +goose Down
DROP TABLE posts;
