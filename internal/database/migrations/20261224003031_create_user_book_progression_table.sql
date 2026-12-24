-- +goose Up
CREATE TABLE user_book_progression (
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    book_id INTEGER NOT NULL REFERENCES books(id) ON DELETE CASCADE,
    track_by TEXT CHECK(track_by in ('pages', 'chapters')) NOT NULL,
    current INTEGER NOT NULL,
    track_count INTEGER NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    updated_at TIMESTAMP NOT NULL DEFAULT (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')),
    PRIMARY KEY (user_id, book_id)
);

-- +goose StatementBegin
CREATE TRIGGER update_user_book_progression_updated_at
AFTER UPDATE ON user_book_progression
FOR EACH ROW
BEGIN
    UPDATE user_book_progression SET updated_at = (strftime('%Y-%m-%dT%H:%M:%SZ', 'now')) WHERE user_id = OLD.user_id AND book_id = OLD.book_id;
END;
-- +goose StatementEnd

-- +goose Down
DROP TRIGGER IF EXISTS update_user_book_progression_updated_at;
DROP TABLE IF EXISTS user_book_progression;
