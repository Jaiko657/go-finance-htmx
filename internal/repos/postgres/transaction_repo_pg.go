package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"go-finance-htmx/internal/domain"
	"go-finance-htmx/internal/repos"
)

type TransactionRepo struct {
	db *sql.DB
}

func NewTransactionRepo(db *sql.DB) *TransactionRepo {
	return &TransactionRepo{db: db}
}

var _ repos.TransactionRepo = (*TransactionRepo)(nil)

func (r *TransactionRepo) Create(ctx context.Context, t *domain.Transaction) error {
	query := `INSERT INTO transactions (id, user_id, occurred_on, kind, amount_cents, currency, category_id, merchant, note, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`
	_, err := r.db.ExecContext(ctx, query,
		t.ID, t.UserID, t.OccurredOn, string(t.Kind), t.AmountCents, t.Currency, t.CategoryID, t.Merchant, t.Note, t.CreatedAt, t.UpdatedAt)
	if err != nil {
		return MapDBError(err)
	}
	return nil
}

func (r *TransactionRepo) GetByID(ctx context.Context, userID, id uuid.UUID) (*domain.Transaction, error) {
	query := `SELECT id, user_id, occurred_on, kind, amount_cents, currency, category_id, merchant, note, created_at, updated_at, deleted_at
		FROM transactions WHERE id = $1 AND user_id = $2`
	var t domain.Transaction
	var kind string
	var deletedAt sql.NullTime
	err := r.db.QueryRowContext(ctx, query, id, userID).Scan(
		&t.ID, &t.UserID, &t.OccurredOn, &kind, &t.AmountCents, &t.Currency, &t.CategoryID, &t.Merchant, &t.Note,
		&t.CreatedAt, &t.UpdatedAt, &deletedAt)
	if err == sql.ErrNoRows {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	t.Kind = domain.Kind(kind)
	if deletedAt.Valid {
		t.DeletedAt = &deletedAt.Time
	}
	return &t, nil
}

func (r *TransactionRepo) List(ctx context.Context, userID uuid.UUID, filter repos.TransactionFilter) ([]*domain.Transaction, error) {
	query := `SELECT id, user_id, occurred_on, kind, amount_cents, currency, category_id, merchant, note, created_at, updated_at, deleted_at
		FROM transactions WHERE user_id = $1 AND deleted_at IS NULL`
	args := []interface{}{userID}
	pos := 2
	if filter.CategoryID != nil {
		query += fmt.Sprintf(` AND category_id = $%d`, pos)
		args = append(args, *filter.CategoryID)
		pos++
	}
	if filter.Kind != nil {
		query += fmt.Sprintf(` AND kind = $%d`, pos)
		args = append(args, string(*filter.Kind))
		pos++
	}
	if filter.From != nil {
		query += fmt.Sprintf(` AND occurred_on >= $%d`, pos)
		args = append(args, *filter.From)
		pos++
	}
	if filter.To != nil {
		query += fmt.Sprintf(` AND occurred_on <= $%d`, pos)
		args = append(args, *filter.To)
		pos++
	}
	query += ` ORDER BY occurred_on DESC, created_at DESC`
	limit := filter.Limit
	if limit <= 0 {
		limit = 50
	}
	query += fmt.Sprintf(` LIMIT $%d`, pos)
	args = append(args, limit)
	pos++
	if filter.Offset > 0 {
		query += fmt.Sprintf(` OFFSET $%d`, pos)
		args = append(args, filter.Offset)
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []*domain.Transaction
	for rows.Next() {
		var t domain.Transaction
		var kind string
		var deletedAt sql.NullTime
		if err := rows.Scan(&t.ID, &t.UserID, &t.OccurredOn, &kind, &t.AmountCents, &t.Currency, &t.CategoryID, &t.Merchant, &t.Note, &t.CreatedAt, &t.UpdatedAt, &deletedAt); err != nil {
			return nil, err
		}
		t.Kind = domain.Kind(kind)
		if deletedAt.Valid {
			t.DeletedAt = &deletedAt.Time
		}
		list = append(list, &t)
	}
	return list, rows.Err()
}

func (r *TransactionRepo) Update(ctx context.Context, t *domain.Transaction) error {
	query := `UPDATE transactions SET occurred_on = $1, kind = $2, amount_cents = $3, currency = $4, category_id = $5, merchant = $6, note = $7, updated_at = $8
		WHERE id = $9 AND user_id = $10 AND deleted_at IS NULL`
	res, err := r.db.ExecContext(ctx, query,
		t.OccurredOn, string(t.Kind), t.AmountCents, t.Currency, t.CategoryID, t.Merchant, t.Note, t.UpdatedAt, t.ID, t.UserID)
	if err != nil {
		return MapDBError(err)
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *TransactionRepo) Delete(ctx context.Context, userID, id uuid.UUID) error {
	query := `UPDATE transactions SET deleted_at = now() WHERE id = $1 AND user_id = $2 AND deleted_at IS NULL`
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