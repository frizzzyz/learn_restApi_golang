package repository

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"pos-api/internal/apperr"
)

// Constraint database adalah lapisan terakhir. Kalau dua request menulis
// bersamaan, service bisa lolos cek duplikat, lalu unique index yang menangkap.
func mapWriteError(err error, conflictMessage, field string) error {
	if err == nil {
		return nil
	}

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}

	switch pgErr.Code {
	case "23505":
		return apperr.Conflict(conflictMessage, apperr.Field{Field: field, Message: conflictMessage})
	case "23503":
		return apperr.Conflict("data masih dipakai catatan lain")
	default:
		return err
	}
}
