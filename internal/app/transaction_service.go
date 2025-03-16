package app

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"go-finance-htmx/internal/domain"
	"go-finance-htmx/internal/repos"
)

type TransactionService struct {
	txRepo repos.TransactionRepo
	catRepo repos.CategoryRepo
}

func NewTransactionService(txRepo repos.TransactionRepo, catRepo repos.CategoryRepo) *TransactionService {
	return &TransactionService{txRepo: txRepo, catRepo: catRepo}
}

func (s *TransactionService) Create(ctx context.Context, userID uuid.UUID, cmd CreateTransactionCmd) (*domain.Transaction, error) {
	if !cmd.Kind.Valid() {
		return nil, domain.ValidationError{Field: "kind", Message: "must be income or expense"}
	}
	if cmd.AmountCents <= 0 {
		return nil, domain.ValidationError{Field: "amount_cents", Message: "must be positive"}
	}
	if cmd.Currency == "" {
		return nil, domain.ValidationError{Field: "currency", Message: "required"}
	}
	cat, err := s.catRepo.GetByID(ctx, userID, cmd.CategoryID)
	if err != nil {
		return nil, fmt.Errorf("get category: %w", err)
	}
	if cat.Kind != cmd.Kind {
		return nil, domain.ValidationError{Field: "category_id", Message: "category kind must match transaction kind"}
	}
	now := time.Now().UTC()
	t := &domain.Transaction{
		ID:          uuid.New(),
		UserID:      userID,
		OccurredOn:  cmd.OccurredOn,
		Kind:        cmd.Kind,
		AmountCents: cmd.AmountCents,
		Currency:    cmd.Currency,
		CategoryID:  cmd.CategoryID,
		Merchant:    cmd.Merchant,
		Note:        cmd.Note,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	if err := s.txRepo.Create(ctx, t); err != nil {
		return nil, fmt.Errorf("create transaction: %w", err)
	}
	return t, nil
}

func (s *TransactionService) GetByID(ctx context.Context, userID, id uuid.UUID) (*domain.Transaction, error) {
	t, err := s.txRepo.GetByID(ctx, userID, id)
	if err != nil {
		return nil, fmt.Errorf("get transaction: %w", err)
	}
	if t.DeletedAt != nil {
		return nil, domain.ErrNotFound
	}
	return t, nil
}

func (s *TransactionService) Update(ctx context.Context, userID, id uuid.UUID, cmd UpdateTransactionCmd) (*domain.Transaction, error) {
	if !cmd.Kind.Valid() {
		return nil, domain.ValidationError{Field: "kind", Message: "must be income or expense"}
	}
	if cmd.AmountCents <= 0 {
		return nil, domain.ValidationError{Field: "amount_cents", Message: "must be positive"}
	}
	if cmd.Currency == "" {
		return nil, domain.ValidationError{Field: "currency", Message: "required"}
	}
	t, err := s.txRepo.GetByID(ctx, userID, id)
	if err != nil {
		return nil, fmt.Errorf("get transaction: %w", err)
	}
	if t.DeletedAt != nil {
		return nil, domain.ErrNotFound
	}
	cat, err := s.catRepo.GetByID(ctx, userID, cmd.CategoryID)
	if err != nil {
		return nil, fmt.Errorf("get category: %w", err)
	}
	if cat.Kind != cmd.Kind {
		return nil, domain.ValidationError{Field: "category_id", Message: "category kind must match transaction kind"}
	}
	t.OccurredOn = cmd.OccurredOn
	t.Kind = cmd.Kind
	t.AmountCents = cmd.AmountCents
	t.Currency = cmd.Currency
	t.CategoryID = cmd.CategoryID
	t.Merchant = cmd.Merchant
	t.Note = cmd.Note
	t.UpdatedAt = time.Now().UTC()
	if err := s.txRepo.Update(ctx, t); err != nil {
		return nil, fmt.Errorf("update transaction: %w", err)
	}
	return t, nil
}

func (s *TransactionService) Delete(ctx context.Context, userID, id uuid.UUID) error {
	if err := s.txRepo.Delete(ctx, userID, id); err != nil {
		return fmt.Errorf("delete transaction: %w", err)
	}
	return nil
}

func (s *TransactionService) List(ctx context.Context, userID uuid.UUID, filter TransactionListFilter) ([]*domain.Transaction, error) {
	f := repos.TransactionFilter{
		CategoryID: filter.CategoryID,
		Kind:       filter.Kind,
		From:       filter.From,
		To:         filter.To,
		Limit:      filter.Limit,
		Offset:     filter.Offset,
	}
	list, err := s.txRepo.List(ctx, userID, f)
	if err != nil {
		return nil, fmt.Errorf("list transactions: %w", err)
	}
	return list, nil
}

func (s *TransactionService) MonthlySummary(ctx context.Context, userID uuid.UUID, year, month int) (*MonthlySummary, error) {
	from := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	to := from.AddDate(0, 1, 0).Add(-time.Nanosecond)
	f := repos.TransactionFilter{From: &from, To: &to, Limit: 10000}
	list, err := s.txRepo.List(ctx, userID, f)
	if err != nil {
		return nil, fmt.Errorf("list transactions for summary: %w", err)
	}
	var income, expense int64
	for _, t := range list {
		if t.Kind == domain.KindIncome {
			income += t.AmountCents
		} else {
			expense += t.AmountCents
		}
	}
	return &MonthlySummary{Year: year, Month: month, IncomeCents: income, ExpenseCents: expense}, nil
}
