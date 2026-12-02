package collection

import (
	"context"
	"database/sql"
	"fmt"
)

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
