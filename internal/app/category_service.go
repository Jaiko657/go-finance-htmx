package app

import (
	"context"
	"time"

	"github.com/google/uuid"

	"go-finance-htmx/internal/domain"
	"go-finance-htmx/internal/repos"
)

type CategoryService struct {
	repo repos.CategoryRepo
}

func NewCategoryService(repo repos.CategoryRepo) *CategoryService {
	return &CategoryService{repo: repo}
}

func (s *CategoryService) Create(ctx context.Context, userID uuid.UUID, cmd CreateCategoryCmd) (*domain.Category, error) {
	if !cmd.Kind.Valid() {
		return nil, domain.ValidationError{Field: "kind", Message: "must be income or expense"}
	}
	if cmd.Name == "" {
		return nil, domain.ValidationError{Field: "name", Message: "required"}
	}
	now := time.Now().UTC()
	c := &domain.Category{
		ID:         uuid.New(),
		UserID:     userID,
		Name:       cmd.Name,
		Kind:       cmd.Kind,
		IsArchived: false,
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.repo.Create(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *CategoryService) GetByID(ctx context.Context, userID, id uuid.UUID) (*domain.Category, error) {
	return s.repo.GetByID(ctx, userID, id)
}

func (s *CategoryService) ListByUser(ctx context.Context, userID uuid.UUID, kind *domain.Kind) ([]*domain.Category, error) {
	return s.repo.ListByUser(ctx, userID, kind)
}

func (s *CategoryService) Update(ctx context.Context, userID, id uuid.UUID, cmd UpdateCategoryCmd) (*domain.Category, error) {
	if !cmd.Kind.Valid() {
		return nil, domain.ValidationError{Field: "kind", Message: "must be income or expense"}
	}
	if cmd.Name == "" {
		return nil, domain.ValidationError{Field: "name", Message: "required"}
	}
	c, err := s.repo.GetByID(ctx, userID, id)
	if err != nil {
		return nil, err
	}
	c.Name = cmd.Name
	c.Kind = cmd.Kind
	c.IsArchived = cmd.IsArchived
	c.UpdatedAt = time.Now().UTC()
	if err := s.repo.Update(ctx, c); err != nil {
		return nil, err
	}
	return c, nil
}

func (s *CategoryService) Delete(ctx context.Context, userID, id uuid.UUID) error {
	return s.repo.Delete(ctx, userID, id)
}
