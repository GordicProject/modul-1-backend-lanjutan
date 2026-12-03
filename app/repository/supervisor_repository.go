package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"api-students/app/model"
)

// Kesalahan aturan bisnis domain supervisor (selain ErrNotFound /
// ErrDuplicate yang sudah ada).
var (
	ErrSupervisorFull        = errors.New("kuota pembimbing sudah penuh")
	ErrAlreadySupervised     = errors.New("mahasiswa sudah dibimbing pembimbing ini")
	ErrNotSupervised        = errors.New("mahasiswa tidak dibimbing pembimbing ini")
)

// SupervisorRepository adalah kontrak penyimpanan supervisor & relasi
// supervisions. Seluruh query jalan di atas DBTX, jadi bisa dipakai di
// luar maupun di dalam transaction (lewat WithTx).
type SupervisorRepository interface {
	// WithTx mengembalikan salinan repository yang menjalankan seluruh
	// query-nya di dalam transaction tx.
	WithTx(tx DBTX) SupervisorRepository

	FindByID(ctx context.Context, id int) (model.Supervisor, error)
	FindByUserID(ctx context.Context, userID int) (model.Supervisor, error)
	FindStudents(ctx context.Context, supervisorID int) ([]model.Supervision, error)

	// LockSupervisor mengunci satu baris supervisor sampai transaction
	// selesai. Baris users yang sama di-lock dulu (kunci pertama, lebih
	// murah) lalu baris supervisors. Tanpa FOR UPDATE, dua request
	// serentak yang menambah supervised_count akan membaca angka yang
	// sama dan lolos dua-duanya.
	LockSupervisor(ctx context.Context, supervisorID int) error

	// IncrementSupervised mengambil satu slot secara ATOMIK: pemeriksaan
	// kuota + penambahan terjadi dalam satu UPDATE.
	IncrementSupervised(ctx context.Context, supervisorID int) (model.Supervisor, error)
	DecrementSupervised(ctx context.Context, supervisorID int) (model.Supervisor, error)

	// InsertSupervision mencatat relasi baru. UNIQUE(supervisor_id,user_id)
	// membuat register ganda gagal dengan ErrDuplicate.
	InsertSupervision(ctx context.Context, supervisorID, userID int) error
	// DeleteSupervision menghapus relasi; bila row tidak ada, ErrNotSupervised.
	DeleteSupervision(ctx context.Context, supervisorID, userID int) error

	// LockUsers mengunci baris users milik beberapa user sekaligus,
	// SELALU urut id menaik — mencegah deadlock antar transaksi.
	LockUsers(ctx context.Context, ids ...int) error

	// UpdateQuota memakai optimistic locking (version) — tidak ada kunci.
	UpdateQuota(ctx context.Context, id, quota, version int) (model.Supervisor, error)
}

const supervisorColumns = `id, user_id, quota, supervised_count, version, created_at`

type supervisorPostgresRepository struct{ db DBTX }

// NewSupervisorRepository menerima DBTX (di main.go adalah pool).
func NewSupervisorRepository(db DBTX) SupervisorRepository {
	return &supervisorPostgresRepository{db: db}
}

func (r *supervisorPostgresRepository) WithTx(tx DBTX) SupervisorRepository {
	return &supervisorPostgresRepository{db: tx}
}

func scanSupervisor(row pgx.Row) (model.Supervisor, error) {
	var s model.Supervisor
	err := row.Scan(&s.ID, &s.UserID, &s.Quota, &s.SupervisedCount, &s.Version, &s.CreatedAt)
	return s, err
}

func (r *supervisorPostgresRepository) FindByID(ctx context.Context, id int) (model.Supervisor, error) {
	s, err := scanSupervisor(r.db.QueryRow(ctx,
		"SELECT "+supervisorColumns+" FROM supervisors WHERE id = $1", id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Supervisor{}, ErrNotFound
		}
		return model.Supervisor{}, fmt.Errorf("mengambil supervisor: %w", err)
	}
	return s, nil
}

func (r *supervisorPostgresRepository) FindByUserID(ctx context.Context, userID int) (model.Supervisor, error) {
	s, err := scanSupervisor(r.db.QueryRow(ctx,
		"SELECT "+supervisorColumns+" FROM supervisors WHERE user_id = $1", userID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Supervisor{}, ErrNotFound
		}
		return model.Supervisor{}, fmt.Errorf("mengambil supervisor by user: %w", err)
	}
	return s, nil
}

func (r *supervisorPostgresRepository) FindStudents(ctx context.Context, supervisorID int) ([]model.Supervision, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, supervisor_id, user_id, assigned_at
		 FROM supervisions
		 WHERE supervisor_id = $1
		 ORDER BY user_id`, supervisorID)
	if err != nil {
		return nil, fmt.Errorf("mengambil daftar bimbingan: %w", err)
	}
	defer rows.Close()
	result := []model.Supervision{}
	for rows.Next() {
		var sv model.Supervision
		if err := rows.Scan(&sv.ID, &sv.SupervisorID, &sv.UserID, &sv.AssignedAt); err != nil {
			return nil, fmt.Errorf("membaca baris bimbingan: %w", err)
		}
		result = append(result, sv)
	}
	return result, rows.Err()
}

// LockSupervisor mengunci baris supervisor sampai transaction selesai.
func (r *supervisorPostgresRepository) LockSupervisor(ctx context.Context, supervisorID int) error {
	var id int
	err := r.db.QueryRow(ctx,
		"SELECT id FROM supervisors WHERE id = $1 FOR UPDATE", supervisorID).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("mengunci supervisor: %w", err)
	}
	return nil
}

// IncrementSupervised mengambil satu slot secara atomik: UPDATE bersyarat
// hanya menaikkan counter bila masih ada slot (supervised_count < quota),
// sekaligus menjadi jaring pengam dari CHECK constraint di level DB.
// UPDATE yang mengenai 0 baris (quota penuh) -> ErrSupervisorFull.
func (r *supervisorPostgresRepository) IncrementSupervised(ctx context.Context, supervisorID int) (model.Supervisor, error) {
	s, err := scanSupervisor(r.db.QueryRow(ctx,
		`UPDATE supervisors SET supervised_count = supervised_count + 1
		 WHERE id = $1 AND supervised_count < quota
		 RETURNING `+supervisorColumns, supervisorID))
	if err == nil {
		return s, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return model.Supervisor{}, fmt.Errorf("menambah bimbingan: %w", err)
	}
	// Baris ada tapi 0 baris ter-update: kuota penuh.
	if _, findErr := r.FindByID(ctx, supervisorID); findErr != nil {
		return model.Supervisor{}, findErr
	}
	return model.Supervisor{}, ErrSupervisorFull
}

func (r *supervisorPostgresRepository) DecrementSupervised(ctx context.Context, supervisorID int) (model.Supervisor, error) {
	s, err := scanSupervisor(r.db.QueryRow(ctx,
		`UPDATE supervisors SET supervised_count = supervised_count - 1
		 WHERE id = $1
		 RETURNING `+supervisorColumns, supervisorID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Supervisor{}, ErrNotFound
		}
		return model.Supervisor{}, fmt.Errorf("mengurangi bimbingan: %w", err)
	}
	return s, nil
}

func (r *supervisorPostgresRepository) InsertSupervision(ctx context.Context, supervisorID, userID int) error {
	_, err := r.db.Exec(ctx,
		"INSERT INTO supervisions (supervisor_id, user_id) VALUES ($1, $2)", supervisorID, userID)
	if err != nil {
		if pgErrorCode(err) == codeUniqueViolation {
			return ErrDuplicate
		}
		return fmt.Errorf("mencatat bimbingan: %w", err)
	}
	return nil
}

// DeleteSupervision menghapus satu baris supervisions.
// DELETE yang mengenai 0 baris TIDAK adalah error di PostgreSQL,
// jadi periksa RowsAffected untuk membedakan "relasi tidak ada".
func (r *supervisorPostgresRepository) DeleteSupervision(ctx context.Context, supervisorID, userID int) error {
	tag, err := r.db.Exec(ctx,
		"DELETE FROM supervisions WHERE supervisor_id = $1 AND user_id = $2", supervisorID, userID)
	if err != nil {
		return fmt.Errorf("menghapus bimbingan: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotSupervised
	}
	return nil
}

// LockUsers mengunci beberapa baris users sekaligus, urut id menaik.
func (r *supervisorPostgresRepository) LockUsers(ctx context.Context, ids ...int) error {
	rows, err := r.db.Query(ctx,
		"SELECT id FROM users WHERE id = ANY($1) ORDER BY id FOR UPDATE", ids)
	if err != nil {
		return fmt.Errorf("mengunci user: %w", err)
	}
	defer rows.Close()
	found := 0
	for rows.Next() {
		found++
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("mengunci user: %w", err)
	}
	if found != len(ids) {
		return ErrNotFound
	}
	return nil
}

// UpdateQuota memakai optimistic locking (version).
// Tidak ada kunci selama form terisi; UPDATE hanya berhasil bila version
// masih sesuai, dan setiap penyimpanan berhasil menaikkan version.
func (r *supervisorPostgresRepository) UpdateQuota(ctx context.Context, id, quota, version int) (model.Supervisor, error) {
	s, err := scanSupervisor(r.db.QueryRow(ctx,
		`UPDATE supervisors SET quota = $1::int, version = version + 1
		 WHERE id = $2 AND version = $3 AND $1::int >= supervised_count
		 RETURNING `+supervisorColumns, quota, id, version))
	if err == nil {
		return s, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return model.Supervisor{}, fmt.Errorf("mengubah kuota: %w", err)
	}
	current, findErr := r.FindByID(ctx, id)
	if findErr != nil {
		return model.Supervisor{}, findErr
	}
	if current.Version != version {
		return model.Supervisor{}, ErrVersionConflict
	}
	return model.Supervisor{}, ErrQuotaBelowFilled
}
