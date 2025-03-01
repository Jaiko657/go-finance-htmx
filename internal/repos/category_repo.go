package repos

import (
	"context"

	"github.com/google/uuid"

	"go-finance-htmx/internal/domain"
)

type CategoryRepo interface {
	Create(ctx context.Context, c *domain.Category) error
	GetByID(ctx context.Context, userID, id uuid.UUID) (*domain.Category, error)
	ListByUser(ctx context.Context, userID uuid.UUID, kind *domain.Kind) ([]*domain.Category, error)
	Update(ctx context.Context, c *domain.Category) error
	Delete(ctx context.Context, userID, id uuid.UUID) error
}
