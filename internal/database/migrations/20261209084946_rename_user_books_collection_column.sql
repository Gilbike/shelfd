-- +goose Up
ALTER TABLE user_books
RENAME COLUMN collection TO shelf;

-- +goose Down
ALTER TABLE user_books
RENAME COLUMN shelf TO collection;
