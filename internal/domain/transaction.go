package domain

import (
	"time"

	"github.com/google/uuid"
)

type Transaction struct {
	ID          uuid.UUID
	UserID      uuid.UUID
	OccurredOn  time.Time
	Kind        Kind
	AmountCents int64
	Currency    string
	CategoryID  uuid.UUID
	Merchant    string
	Note        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   *time.Time
}
