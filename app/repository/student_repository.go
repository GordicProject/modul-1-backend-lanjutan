// Package repository adalah layer Interface Adapters (Gateway):
// menerjemahkan kebutuhan penyimpanan menjadi perintah teknis (SQL).
// Package ini TIDAK mengenal HTTP — tidak mengimpor fiber maupun net/http.
package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-students/app/model"
)

// Sentinel error yang diteruskan ke layer service untuk dipetakan ke HTTP.
var (
	// ErrNotFound diturunkan dari pgx.ErrNoRows atau hasil update/delete
	// yang tidak menyentuh baris mana pun.
	ErrNotFound = errors.New("data tidak ditemukan")
	// ErrDuplicate muncul saat melanggar constraint UNIQUE (NIM).
	ErrDuplicate = errors.New("data duplikat")
)

// StudentRepository adalah kontrak penyimpanan student.
// Layer use case (service) hanya mengenal interface ini, bukan
// implementasi PostgreSQL-nya — itulah inti dependency inversion.
type StudentRepository interface {
	Create(ctx context.Context, s model.Student) (model.Student, error)
	FindByID(ctx context.Context, id int) (model.Student, error)
	FindAll(ctx context.Context, q model.ListQuery) ([]model.Student, int, error)
	// FindAfterCursor mengambil satu halaman dengan keyset pagination.
	FindAfterCursor(ctx context.Context, q model.CursorQuery) ([]model.Student, error)
	Update(ctx context.Context, s model.Student) (model.Student, error)
	// UpdatePartial hanya mengubah field yang non-nil.
	UpdatePartial(ctx context.Context, id int, patch model.PatchStudentRequest) (model.Student, error)
	Delete(ctx context.Context, id int) error
}

// studentRepository adalah implementasi PostgreSQL dari kontrak di atas.
type studentRepository struct {
	pool *pgxpool.Pool
}

// NewStudentRepository membuat instance repository.
func NewStudentRepository(pool *pgxpool.Pool) StudentRepository {
	return &studentRepository{pool: pool}
}

// whitelistSort memastikan klausa ORDER BY hanya memakai nama kolom
// yang dikenal. ORDER BY adalah satu-satunya bagian SQL yang tak bisa
// di-parameterisasi, jadi teksnya disaring lewat map (anti-injection).
var whitelistSort = map[string]string{
	"id":      "id",
	"nim":     "nim",
	"name":    "name",
	"grade":   "grade",
	"isActive": "is_active",
}

// terjemahkan memetakan error pgx ke sentinel error repository.
func terjemahkan(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
		return ErrDuplicate
	}
	return err
}

func (r *studentRepository) Create(ctx context.Context, s model.Student) (model.Student, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO students (nim, name, grade, is_active)
		 VALUES ($1, $2, $3, $4)
		 RETURNING id, nim, name, grade, is_active, created_at`,
		s.NIM, s.Name, s.Grade, s.IsActive,
	)
	if err := r.scanStudent(row, &s); err != nil {
		return model.Student{}, terjemahkan(err)
	}
	return s, nil
}

func (r *studentRepository) FindByID(ctx context.Context, id int) (model.Student, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, nim, name, grade, is_active, created_at FROM students WHERE id = $1`, id,
	)
	var s model.Student
	if err := r.scanStudent(row, &s); err != nil {
		return model.Student{}, terjemahkan(err)
	}
	return s, nil
}

func (r *studentRepository) FindAll(ctx context.Context, q model.ListQuery) ([]model.Student, int, error) {
	// Susun WHERE dari filter opsional. Semua nilai klien = parameter.
	var conds []string
	var args []any
	n := 0
	addArg := func(v any) int {
		n++
		args = append(args, v)
		return n
	}
	if q.Search != "" {
		conds = append(conds, fmt.Sprintf("name ILIKE $%d", addArg("%"+q.Search+"%")))
	}
	if q.IsActive != nil {
		conds = append(conds, fmt.Sprintf("is_active = $%d", addArg(*q.IsActive)))
	}
	if q.MinGrade != nil {
		conds = append(conds, fmt.Sprintf("grade >= $%d", addArg(*q.MinGrade)))
	}
	if q.MaxGrade != nil {
		conds = append(conds, fmt.Sprintf("grade <= $%d", addArg(*q.MaxGrade)))
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	// COUNT dengan WHERE yang sama, tanpa LIMIT.
	var total int
	if len(args) > 0 {
		if err := r.pool.QueryRow(ctx,
			"SELECT COUNT(*) FROM students"+where, args...).Scan(&total); err != nil {
			return nil, 0, err
		}
	} else if err := r.pool.QueryRow(ctx, "SELECT COUNT(*) FROM students").Scan(&total); err != nil {
		return nil, 0, err
	}

	// ORDER BY lewat whitelist.
	sortCol, ok := whitelistSort[q.Sort]
	if !ok {
		sortCol = "id"
	}
	order := q.Order
	if order != "asc" && order != "desc" {
		order = "asc"
	}

	limit, offset := q.Limit, q.Offset()
	// Parameter LIMIT/OFFSET butuh nomor argumen setelah WHERE.
	limitIdx, offsetIdx := addArg(limit), addArg(offset)

	query := fmt.Sprintf(
		"SELECT id, nim, name, grade, is_active, created_at FROM students%s ORDER BY %s %s LIMIT $%d OFFSET $%d",
		where, sortCol, order, limitIdx, offsetIdx,
	)
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]model.Student, 0, limit)
	for rows.Next() {
		var s model.Student
		if err := rows.Scan(&s.ID, &s.NIM, &s.Name, &s.Grade, &s.IsActive, &s.CreatedAt); err != nil {
			return nil, 0, err
		}
		out = append(out, s)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func (r *studentRepository) Update(ctx context.Context, s model.Student) (model.Student, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE students SET nim=$1, name=$2, grade=$3, is_active=$4 WHERE id=$5
		 RETURNING id, nim, name, grade, is_active, created_at`,
		s.NIM, s.Name, s.Grade, s.IsActive, s.ID,
	)
	if err := r.scanStudent(row, &s); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Student{}, ErrNotFound
		}
		return model.Student{}, terjemahkan(err)
	}
	return s, nil
}

func (r *studentRepository) UpdatePartial(ctx context.Context, id int, patch model.PatchStudentRequest) (model.Student, error) {
	// Susun SET hanya dari field yang non-nil (partial).
	var sets []string
	var args []any
	addArg := func(v any) int {
		args = append(args, v)
		return len(args)
	}
	if patch.NIM != nil {
		sets = append(sets, fmt.Sprintf("nim = $%d", addArg(*patch.NIM)))
	}
	if patch.Name != nil {
		sets = append(sets, fmt.Sprintf("name = $%d", addArg(*patch.Name)))
	}
	if patch.Grade != nil {
		sets = append(sets, fmt.Sprintf("grade = $%d", addArg(*patch.Grade)))
	}
	if patch.IsActive != nil {
		sets = append(sets, fmt.Sprintf("is_active = $%d", addArg(*patch.IsActive)))
	}
	if len(sets) == 0 {
		// Tidak ada yang diubah: kembalikan data yang ada apa adanya.
		return r.FindByID(ctx, id)
	}
	args = append(args, id) // $ untuk WHERE
	query := fmt.Sprintf(
		"UPDATE students SET %s WHERE id = $%d RETURNING id, nim, name, grade, is_active, created_at",
		strings.Join(sets, ", "), len(args),
	)
	row := r.pool.QueryRow(ctx, query, args...)
	var s model.Student
	if err := r.scanStudent(row, &s); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Student{}, ErrNotFound
		}
		return model.Student{}, terjemahkan(err)
	}
	return s, nil
}

func (r *studentRepository) Delete(ctx context.Context, id int) error {
	tag, err := r.pool.Exec(ctx, "DELETE FROM students WHERE id = $1", id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// FindAfterCursor mengambil satu halaman memakai keyset pagination.
//
// id ikut dibandingkan karena created_at TIDAK dijamin unik. Jumlah
// yang diminta sengaja limit+1; baris tambahan hanya menandai
// "masih ada halaman berikutnya?" tanpa COUNT(*) atas seluruh tabel.
func (r *studentRepository) FindAfterCursor(
	ctx context.Context, q model.CursorQuery,
) ([]model.Student, error) {
	args := []any{}
	where := " WHERE 1 = 1"

	if q.Search != "" {
		args = append(args, "%"+q.Search+"%")
		where += fmt.Sprintf(" AND name ILIKE $%d", len(args))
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
		"SELECT id, nim, name, grade, is_active, created_at FROM students%s ORDER BY created_at DESC, id DESC LIMIT $%d",
		where, len(args))

	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("mengambil daftar student: %w", err)
	}
	defer rows.Close()

	result := []model.Student{}
	for rows.Next() {
		var s model.Student
		if err := rows.Scan(&s.ID, &s.NIM, &s.Name, &s.Grade, &s.IsActive, &s.CreatedAt); err != nil {
			return nil, fmt.Errorf("membaca row student: %w", err)
		}
		result = append(result, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("membaca hasil query: %w", err)
	}
	return result, nil
}

// scanStudent men-scan satu baris ke struct. Baris (pgx.Row) & rows
// memakai method Scan yang sama bentuknya.
func (r *studentRepository) scanStudent(row pgx.Row, s *model.Student) error {
	return row.Scan(&s.ID, &s.NIM, &s.Name, &s.Grade, &s.IsActive, &s.CreatedAt)
}
