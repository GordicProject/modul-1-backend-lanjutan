package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-students/app/model"
)

// TokenRepository adalah kontrak penyimpanan refresh token.
// Yang disimpan adalah hash (SHA-256) token acak, BUKAN token aslinya.
type TokenRepository interface {
	// Save menyimpan refresh token baru (hash + masa berlaku).
	Save(ctx context.Context, t model.RefreshToken) error
	// FindActive mengambil token yang belum dicabut DAN belum kedaluwarsa.
	// Filter kedua syarat ini dilakukan oleh database agar tidak ada jalur
	// kode yang bisa melupakannya.
	FindActive(ctx context.Context, tokenHash string) (model.RefreshToken, error)
	// Revoke mencabut satu token (isi revoked_at). Dipakai saat rotasi
	// (token lama digantikan token baru) dan saat logout.
	Revoke(ctx context.Context, tokenHash string) error
	// RevokeAllForUser mencabut SEMUA token aktif milik satu user.
	// Dipakai saat user mengganti password atau saat terindikasi
	// token disalahgunakan.
	RevokeAllForUser(ctx context.Context, userID int) error
}

// tokenPostgresRepository adalah implementasi PostgreSQL.
type tokenPostgresRepository struct {
	pool *pgxpool.Pool
}

// NewTokenRepository membuat instance repository.
func NewTokenRepository(pool *pgxpool.Pool) TokenRepository {
	return &tokenPostgresRepository{pool: pool}
}

func (r *tokenPostgresRepository) Save(ctx context.Context, t model.RefreshToken) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO refresh_tokens (user_id, token_hash, expires_at)
		 VALUES ($1, $2, $3)`,
		t.UserID, t.TokenHash, t.ExpiresAt,
	)
	if err != nil {
		return fmt.Errorf("menyimpan refresh token: %w", err)
	}
	return nil
}

// FindActive mengembalikan ErrNotFound bila token tidak ada, sudah dicabut,
// atau sudah lewat masa berlakunya.
func (r *tokenPostgresRepository) FindActive(
	ctx context.Context, tokenHash string,
) (model.RefreshToken, error) {
	var t model.RefreshToken
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, token_hash, expires_at, revoked_at, created_at
		 FROM refresh_tokens
		 WHERE token_hash = $1
		   AND revoked_at IS NULL
		   AND expires_at > NOW()`, tokenHash,
	).Scan(&t.ID, &t.UserID, &t.TokenHash, &t.ExpiresAt, &t.RevokedAt, &t.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.RefreshToken{}, ErrNotFound
		}
		return model.RefreshToken{}, fmt.Errorf("mengambil refresh token: %w", err)
	}
	return t, nil
}

// Revoke mengisi revoked_at pada satu token yang masih aktif.
// Tidak mengembalikan error bila tidak ada baris yang berubah:
// mencabut token yang sudah dicabut / tidak ada adalah operasi idempoten.
func (r *tokenPostgresRepository) Revoke(ctx context.Context, tokenHash string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = NOW()
		  WHERE token_hash = $1 AND revoked_at IS NULL`, tokenHash,
	)
	if err != nil {
		return fmt.Errorf("mencabut refresh token: %w", err)
	}
	return nil
}

// RevokeAllForUser mencabut seluruh refresh token aktif milik user.
func (r *tokenPostgresRepository) RevokeAllForUser(
	ctx context.Context, userID int,
) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE refresh_tokens SET revoked_at = NOW()
		  WHERE user_id = $1 AND revoked_at IS NULL`, userID,
	)
	if err != nil {
		return fmt.Errorf("mencabut seluruh refresh token user: %w", err)
	}
	return nil
}
