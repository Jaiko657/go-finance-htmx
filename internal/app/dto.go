package app

import (
	"time"

	"github.com/google/uuid"

	"go-finance-htmx/internal/domain"
)

type CreateTransactionCmd struct {
	OccurredOn  time.Time
	Kind        domain.Kind
	AmountCents int64
	Currency    string
	CategoryID  uuid.UUID
	Merchant    string
	Note        string
}

type UpdateTransactionCmd struct {
	OccurredOn  time.Time
	Kind        domain.Kind
	AmountCents int64
	Currency    string
	CategoryID  uuid.UUID
	Merchant    string
	Note        string
}

type TransactionListFilter struct {
	CategoryID *uuid.UUID
	Kind       *domain.Kind
	From       *time.Time
	To         *time.Time
	Limit      int
	Offset     int
}

type MonthlySummary struct {
	Year          int
	Month         int
	IncomeCents   int64
	ExpenseCents  int64
}

type CreateCategoryCmd struct {
	Name string
	Kind domain.Kind
}

type UpdateCategoryCmd struct {
	Name       string
	Kind       domain.Kind
	IsArchived bool
}
