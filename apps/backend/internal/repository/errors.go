package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// ErrConflict untuk pelanggaran unique/FK (SQLSTATE 23505/23503).
var ErrConflict = errors.New("conflict")

// ErrInvalid untuk pelanggaran CHECK constraint (SQLSTATE 23514).
var ErrInvalid = errors.New("invalid value")

// mapPgErr menerjemahkan error Postgres ke error semantik repository.
func mapPgErr(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	switch pgErr.Code {
	case "23505", "23503": // unique_violation, foreign_key_violation
		return ErrConflict
	case "23514": // check_violation
		return ErrInvalid
	}
	return err
}
