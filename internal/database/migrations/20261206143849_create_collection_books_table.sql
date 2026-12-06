-- +goose Up
CREATE TABLE collection_books (
    collection_id BLOB NOT NULL REFERENCES collections(id) ON DELETE CASCADE,
    book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (collection_id, book_id)
);

-- +goose Down
DROP TABLE IF EXISTS collection_books;
