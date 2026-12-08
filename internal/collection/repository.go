package collection

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"uuid"

	"github.com/Gilbike/shelfd/internal/core/errs"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var updateFieldAllowList = map[string]bool{
	"name": true,
}

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) FetchForUser(ctx context.Context, userId int64) ([]Collection, error) {
	const query = `
		SELECT id, name, created_at, updated_at
		FROM collections
		WHERE user_id = ?;
	`

	rows, err := r.db.QueryContext(ctx, query, userId)
	if err != nil {
		return nil, fmt.Errorf("failed to get collections: %w", err)
	}
	defer rows.Close()

	collections := []Collection{}

	for rows.Next() {
		var collection Collection
		err := rows.Scan(
			&collection.ID,
			&collection.Name,
			&collection.CreatedAt,
			&collection.UpdatedAt,
		)
		if err != nil {
			return collections, fmt.Errorf("failed to scan row to book: %w", err)
		}
		collections = append(collections, collection)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}

	return collections, nil
}

func (r *Repository) FindById(ctx context.Context, collectionId uuid.UUID) (*Collection, error) {
	const query = `
		SELECT id, name, user_id, created_at, updated_at
		FROM collections
		WHERE id = ?;
	`

	var collection Collection

	row := r.db.QueryRowContext(ctx, query, collectionId)
	err := row.Scan(&collection.ID, &collection.Name, &collection.UserId, &collection.CreatedAt, &collection.UpdatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, errs.ErrNotFound
		}
		return nil, fmt.Errorf("failed to read collection from database: %w", err)
	}

	return &collection, nil
}

func (r *Repository) Create(ctx context.Context, collection *Collection) error {
	const query = `
		INSERT INTO collections (id, name, user_id, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?);
	`

	_, err := r.db.ExecContext(ctx, query, collection.ID, collection.Name, collection.UserId, collection.CreatedAt, collection.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to insert collection: %w", err)
	}

	return nil
}

func (r *Repository) Update(ctx context.Context, id uuid.UUID, dirtyFields map[string]any) error {
	fields, values, err := r.sanitizeFields(dirtyFields)
	if err != nil {
		return err
	}
	values = append(values, id)

	//nolint:gosec // disable G201 // Safety: values and fields are sanitized with sanitizeFields
	query := fmt.Sprintf("UPDATE collections SET %s WHERE id = ?", fields)
	//nolint:gosec // disable G701 // Safety: values and fields are sanitized with sanitizeFields
	result, err := r.db.ExecContext(ctx, query, values...)
	if err != nil {
		return fmt.Errorf("failed to update collection %d: %w", id, err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to update collection: %w", err)
	}

	if affected == 0 {
		return errs.ErrNotFound
	}

	return nil
}

func (r *Repository) InsertBook(ctx context.Context, collectionId uuid.UUID, bookId int64) error {
	const query = `
		INSERT INTO collection_books (collection_id, book_id)
		VALUES (?, ?);
	`

	_, err := r.db.ExecContext(ctx, query, collectionId, bookId)
	if err != nil {
		var sqliteError *sqlite.Error
		if errors.As(err, &sqliteError) {
			if sqliteError.Code() == sqlite3.SQLITE_CONSTRAINT_FOREIGNKEY {
				return errs.ErrNotFound
			} else if sqliteError.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE || sqliteError.Code() == sqlite3.SQLITE_CONSTRAINT_PRIMARYKEY {
				return errs.ErrAlreadyExists
			}
		}
		return fmt.Errorf("failed to insert book: %w", err)
	}

	return nil
}

func (r *Repository) RemoveBook(ctx context.Context, collectionId uuid.UUID, bookId int64) error {
	const query = `
		DELETE FROM collection_books
		WHERE collection_id = ? AND book_id = ?;
	`

	result, err := r.db.ExecContext(ctx, query, collectionId, bookId)
	if err != nil {
		return fmt.Errorf("failed to delete book from collection: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to delete book from collection: %w", err)
	}

	if affected == 0 {
		return errs.ErrNotFound
	}

	return nil
}

func (r *Repository) Delete(ctx context.Context, collectionId uuid.UUID) error {
	const query = `DELETE FROM collections WHERE id = ?;`

	result, err := r.db.ExecContext(ctx, query, collectionId)
	if err != nil {
		return fmt.Errorf("failed to delete collection: %w", err)
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to delete collection: %w", err)
	}

	if affected == 0 {
		return errs.ErrNotFound
	}

	return nil
}

// TODO: get slices and remove hardcoded capacity (derived from: updateFieldAllowList)
func (r *Repository) sanitizeFields(fields map[string]any) (string, []any, error) {
	keys := make([]string, 0, len(fields))
	values := make([]any, 0, len(fields)+1)

	for field, val := range fields {
		if !updateFieldAllowList[field] {
			continue
		}
		keys = append(keys, fmt.Sprintf("%s = ?", field))
		values = append(values, val)
	}

	if len(keys) == 0 {
		return "", nil, errors.New("no valid fields")
	}

	return strings.Join(keys, ", "), values, nil
}
