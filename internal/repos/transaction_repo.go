package repos

import (
	"context"
	"time"

	"github.com/google/uuid"

	"go-finance-htmx/internal/domain"
)

type TransactionFilter struct {
	CategoryID *uuid.UUID
	Kind       *domain.Kind
	From       *time.Time
	To         *time.Time
	Limit      int
	Offset     int
}

type TransactionRepo interface {
	Create(ctx context.Context, t *domain.Transaction) error
	GetByID(ctx context.Context, userID, id uuid.UUID) (*domain.Transaction, error)
	List(ctx context.Context, userID uuid.UUID, filter TransactionFilter) ([]*domain.Transaction, error)
	Update(ctx context.Context, t *domain.Transaction) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
}
