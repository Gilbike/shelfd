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
