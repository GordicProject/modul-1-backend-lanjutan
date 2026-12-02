package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Kode SQLSTATE dari PostgreSQL yang perlu dikenali aplikasi.
const (
	codeUniqueViolation      = "23505"
	codeSerializationFailure = "40001"
	codeDeadlockDetected     = "40P01"
)

// DBTX adalah kemampuan minimum untuk menjalankan query.
// *pgxpool.Pool dan pgx.Tx sama-sama memenuhi interface ini, sehingga
// repository yang bekerja di atas DBTX bisa dipakai baik di luar maupun
// di dalam transaction.
type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// pgErrorCode mengambil kode SQLSTATE dari error pgx, bila ada.
// Dipakai untuk mengenali unique violation (23505), serialization
// failure (40001), dan deadlock (40P01) tanpa membandingkan teks pesan.
func pgErrorCode(err error) string {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code
	}
	return ""
}
