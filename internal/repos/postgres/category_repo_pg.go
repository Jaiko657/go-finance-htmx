package postgres

import (
	"context"
	"database/sql"

	"github.com/google/uuid"

	"go-finance-htmx/internal/domain"
	"go-finance-htmx/internal/repos"
)

type CategoryRepo struct {
	db *sql.DB
}

func NewCategoryRepo(db *sql.DB) *CategoryRepo {
	return &CategoryRepo{db: db}
}

var _ repos.CategoryRepo = (*CategoryRepo)(nil)

func (r *CategoryRepo) Create(ctx context.Context, c *domain.Category) error {
	query := `INSERT INTO categories (id, user_id, name, kind, is_archived, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)`
	_, err := r.db.ExecContext(ctx, query, c.ID, c.UserID, c.Name, string(c.Kind), c.IsArchived, c.CreatedAt, c.UpdatedAt)
	if err != nil {
		return MapDBError(err)
	}
	return nil
}

func (r *CategoryRepo) GetByID(ctx context.Context, userID, id uuid.UUID) (*domain.Category, error) {
	query := `SELECT id, user_id, name, kind, is_archived, created_at, updated_at FROM categories WHERE id = $1 AND user_id = $2`
	var c domain.Category
	var kind string
	err := r.db.QueryRowContext(ctx, query, id, userID).Scan(&c.ID, &c.UserID, &c.Name, &kind, &c.IsArchived, &c.CreatedAt, &c.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	c.Kind = domain.Kind(kind)
	return &c, nil
}

func (r *CategoryRepo) ListByUser(ctx context.Context, userID uuid.UUID, kind *domain.Kind) ([]*domain.Category, error) {
	query := `SELECT id, user_id, name, kind, is_archived, created_at, updated_at FROM categories WHERE user_id = $1`
	args := []interface{}{userID}
	if kind != nil {
		query += ` AND kind = $2`
		args = append(args, string(*kind))
	}
	query += ` ORDER BY name`
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.Category
	for rows.Next() {
		var c domain.Category
		var k string
		if err := rows.Scan(&c.ID, &c.UserID, &c.Name, &k, &c.IsArchived, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.Kind = domain.Kind(k)
		list = append(list, &c)
	}
	return list, rows.Err()
}

func (r *CategoryRepo) Update(ctx context.Context, c *domain.Category) error {
	query := `UPDATE categories SET name = $1, kind = $2, is_archived = $3, updated_at = $4 WHERE id = $5 AND user_id = $6`
	res, err := r.db.ExecContext(ctx, query, c.Name, string(c.Kind), c.IsArchived, c.UpdatedAt, c.ID, c.UserID)
	if err != nil {
		return MapDBError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *CategoryRepo) Delete(ctx context.Context, userID, id uuid.UUID) error {
	query := `DELETE FROM categories WHERE id = $1 AND user_id = $2`
	res, err := r.db.ExecContext(ctx, query, id, userID)
	if err != nil {
		return MapDBError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}
