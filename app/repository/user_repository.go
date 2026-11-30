package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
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
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		return ErrNotFound
	default:
		return fmt.Errorf("user repository: %w", err)
	}
}
