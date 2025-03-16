package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"go-finance-htmx/internal/domain"
)

const (
	pgCodeForeignKeyViolation = "23503"
	pgCodeUniqueViolation     = "23505"
	pgCodeNotNullViolation    = "23502"
	pgCodeCheckViolation      = "23514"
)

func MapDBError(err error) error {
	if err == nil {
		return nil
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	switch pgErr.Code {
	case pgCodeForeignKeyViolation:
		return domain.ErrInUse
	case pgCodeUniqueViolation:
		return domain.ErrConflict
	case pgCodeNotNullViolation, pgCodeCheckViolation:
		return domain.ErrInvalid
	default:
		return err
	}
}
