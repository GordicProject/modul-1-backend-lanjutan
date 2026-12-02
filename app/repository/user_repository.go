package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-students/app/model"
)

// UserRepository adalah kontrak penyimpanan user (pemakai aplikasi).
// Mengikuti pola yang sama dengan StudentRepository: layer service hanya
// mengenal interface ini, bukan implementasi PostgreSQL.
type UserRepository interface {
	// Create menyimpan user baru (password sudah di-hash oleh pemanggil).
	// Mengembalikan ErrDuplicate bila username atau email sudah ada.
	Create(ctx context.Context, u model.User) (model.User, error)
	// FindByID mengambil user berdasarkan id; ErrNotFound bila tidak ada.
	FindByID(ctx context.Context, id int) (model.User, error)
	// FindByUsername dipakai saat login. Pencocokan tidak membedakan
	// huruf besar dan kecil (sesuai unique index case-insensitive).
	FindByUsername(ctx context.Context, username string) (model.User, error)
	// FindAll dipakai admin untuk melihat daftar user; mengembalikan
	// seluruh user tanpa paging (jumlah user dalam praktikum kecil).
	FindAll(ctx context.Context) ([]model.User, error)
	// UpdateRole mengubah role satu user (mis. mempromosikan jadi
	// admin, atau menurunkan kembali jadi user).
	UpdateRole(ctx context.Context, id int, role string) (model.User, error)
	// SetActive menyalin/menonaktifkan akun satu user.
	SetActive(ctx context.Context, id int, active bool) (model.User, error)
	// UpdatePassword mengganti hash password satu user.
	// Pemanggil sudah menyimpan hash bcrypt, bukan plain text.
	// Mengembalikan ErrNotFound bila id tidak ada.
	UpdatePassword(ctx context.Context, id int, hash string) error
	// FindAfterCursor mengambil satu halaman memakai keyset pagination.
	FindAfterCursor(ctx context.Context, q model.CursorQuery) ([]model.User, error)
}

// userPostgresRepository adalah implementasi PostgreSQL.
type userPostgresRepository struct {
	pool *pgxpool.Pool
}

// NewUserRepository membuat instance repository.
func NewUserRepository(pool *pgxpool.Pool) UserRepository {
	return &userPostgresRepository{pool: pool}
}

const userSelect = `id, username, email, password, role, is_active, created_at`

func (r *userPostgresRepository) Create(ctx context.Context, u model.User) (model.User, error) {
	err := r.pool.QueryRow(ctx,
		`INSERT INTO users (username, email, password, role, is_active)
		 VALUES ($1, $2, $3, $4, $5)
		 RETURNING id, created_at`,
		u.Username, u.Email, u.Password, u.Role, u.IsActive,
	).Scan(&u.ID, &u.CreatedAt)
	if err != nil {
		return model.User{}, terjemahkanUser(err)
	}
	return u, nil
}

func (r *userPostgresRepository) FindByID(ctx context.Context, id int) (model.User, error) {
	var u model.User
	err := r.pool.QueryRow(ctx,
		`SELECT `+userSelect+` FROM users WHERE id = $1`, id,
	).Scan(&u.ID, &u.Username, &u.Email, &u.Password,
		&u.Role, &u.IsActive, &u.CreatedAt)
	if err != nil {
		return model.User{}, terjemahkanUser(err)
	}
	return u, nil
}

// FindByUsername memakai LOWER() agar pencarian tidak membedakan huruf
// besar/kecil, sama seperti unique index yang sudah dibuat.
func (r *userPostgresRepository) FindByUsername(
	ctx context.Context, username string,
) (model.User, error) {
	var u model.User
	err := r.pool.QueryRow(ctx,
		`SELECT `+userSelect+`
		 FROM users WHERE LOWER(username) = LOWER($1)`, username,
	).Scan(&u.ID, &u.Username, &u.Email, &u.Password,
		&u.Role, &u.IsActive, &u.CreatedAt)
	if err != nil {
		return model.User{}, terjemahkanUser(err)
	}
	return u, nil
}

// terjemahkanUser memetakan error pgx ke sentinel error repository.
func terjemahkanUser(err error) error {
	var pgErr *pgconn.PgError
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ErrNotFound
	case errors.As(err, &pgErr) && pgErr.Code == "23505": // unique_violation
		return ErrDuplicate
	default:
		return fmt.Errorf("user repository: %w", err)
	}
}

// FindAll: seluruh user, urut berdasarkan id. Password tetap di-scan
// tetapi tidak pernah keluar dari layer repository — handler memakai
// model.User yang sudah menandai password dengan json:"-".
func (r *userPostgresRepository) FindAll(ctx context.Context) ([]model.User, error) {
	rows, err := r.pool.Query(ctx,
		"SELECT "+userSelect+" FROM users ORDER BY id")
	if err != nil {
		return nil, fmt.Errorf("menyatakan daftar user: %w", err)
	}
	defer rows.Close()

	out := make([]model.User, 0, 16)
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Password,
			&u.Role, &u.IsActive, &u.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// UpdateRole: ubah role satu user. Mengembalikan ErrNotFound bila id
// tidak ada; constraint CHECK di database memvalidasi isi kolom role
// (hanya 'user' atau 'admin').
func (r *userPostgresRepository) UpdateRole(
	ctx context.Context, id int, role string,
) (model.User, error) {
	var u model.User
	err := r.pool.QueryRow(ctx,
		`UPDATE users SET role = $1 WHERE id = $2
		 RETURNING `+userSelect,
		role, id,
	).Scan(&u.ID, &u.Username, &u.Email, &u.Password,
		&u.Role, &u.IsActive, &u.CreatedAt)
	if err != nil {
		return model.User{}, terjemahkanUser(err)
	}
	return u, nil
}

// SetActive: salin/aktifkan user satu.
func (r *userPostgresRepository) SetActive(
	ctx context.Context, id int, active bool,
) (model.User, error) {
	var u model.User
	err := r.pool.QueryRow(ctx,
		`UPDATE users SET is_active = $1 WHERE id = $2
		 RETURNING `+userSelect,
		active, id,
	).Scan(&u.ID, &u.Username, &u.Email, &u.Password,
		&u.Role, &u.IsActive, &u.CreatedAt)
	if err != nil {
		return model.User{}, terjemahkanUser(err)
	}
	return u, nil
}

// UpdatePassword: tulis hash bcrypt baru. Pemanggil (service)
// sudah mem-hash lewat helper.HashPassword, jadi repository
// tidak tahu format hash apa pun — ia hanya menyimpan string.
func (r *userPostgresRepository) UpdatePassword(
	ctx context.Context, id int, hash string,
) error {
	tag, err := r.pool.Exec(ctx,
		"UPDATE users SET password = $1 WHERE id = $2",
		hash, id,
	)
	if err != nil {
		return fmt.Errorf("mengubah password: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// FindAfterCursor mengambil satu halaman memakai keyset pagination.
//
// id ikut dibandingkan karena created_at TIDAK dijamin unik. Bila dua
// baris dibuat pada mikrodetik yang sama dan hanya created_at yang
// dibandingkan, salah satu baris akan terlewat atau terkirim dua kali.
//
// Jumlah yang diminta sengaja limit+1. Baris tambahan itu tidak dikirim
// ke client; keberadaannya hanya dipakai untuk menjawab "masih ada
// halaman berikutnya?" tanpa perlu COUNT(*) atas seluruh tabel.
func (r *userPostgresRepository) FindAfterCursor(
	ctx context.Context, q model.CursorQuery,
) ([]model.User, error) {
	args := []any{}
	where := " WHERE 1 = 1"

	if q.Search != "" {
		args = append(args, "%"+q.Search+"%")
		where += fmt.Sprintf(" AND username ILIKE $%d", len(args))
	}
	if q.IsActive != nil {
		args = append(args, *q.IsActive)
		where += fmt.Sprintf(" AND is_active = $%d", len(args))
	}
	if q.After != nil {
		args = append(args, q.After.CreatedAt, q.After.ID)
		where += fmt.Sprintf(" AND (created_at, id) < ($%d, $%d)",
			len(args)-1, len(args))
	}

	args = append(args, q.Limit+1)
	query := fmt.Sprintf(
		"SELECT %s FROM users%s ORDER BY created_at DESC, id DESC LIMIT $%d",
		userSelect, where, len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("mengambil daftar user: %w", err)
	}
	defer rows.Close()

	result := []model.User{}
	for rows.Next() {
		var u model.User
		if err := rows.Scan(&u.ID, &u.Username, &u.Email, &u.Password,
			&u.Role, &u.IsActive, &u.CreatedAt); err != nil {
			return nil, fmt.Errorf("membaca row user: %w", err)
		}
		result = append(result, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("membaca hasil query: %w", err)
	}
	return result, nil
}
