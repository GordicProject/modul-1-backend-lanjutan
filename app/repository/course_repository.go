package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"api-students/app/model"
)

// Kesalahan aturan bisnis khusus domain kelas, selain ErrNotFound dan
// ErrDuplicate yang sudah ada di repository student.
var (
	ErrCourseFull      = errors.New("kuota kelas sudah penuh")
	ErrNotEnrolled     = errors.New("tidak terdaftar di kelas ini")
	ErrVersionConflict = errors.New("data sudah diubah pihak lain")
	ErrQuotaBelowFilled = errors.New("kuota lebih kecil dari jumlah peserta")
)

// CourseRepository adalah kontrak penyimpanan kelas dan KRS.
// Seluruh query berjalan di atas DBTX, sehingga repository ini bisa
// bekerja di luar transaction (pool) maupun di dalamnya (lewat WithTx).
type CourseRepository interface {
	// WithTx mengembalikan salinan repository yang menjalankan seluruh
	// query-nya di dalam transaction tx.
	//
	// Tipe kembalian HARUS CourseRepository (sama dengan interface),
	// bukan *coursePostgresRepository: layer service memegang interface,
	// dan method set-nya harus identik dengan interface.
	WithTx(tx DBTX) CourseRepository

	FindAll(ctx context.Context) ([]model.Course, error)
	FindByID(ctx context.Context, id int) (model.Course, error)
	FindByStudent(ctx context.Context, userID int) ([]model.Course, error)

	InsertEnrollment(ctx context.Context, courseID, userID int) error
	LockStudent(ctx context.Context, userID int) error
	SumCredits(ctx context.Context, userID int) (int, error)
	IncrementEnrolled(ctx context.Context, courseID int) (model.Course, error)
	DecrementEnrolled(ctx context.Context, courseID int) (model.Course, error)
	DeleteEnrollment(ctx context.Context, courseID, userID int) error
	LockCourses(ctx context.Context, ids ...int) error
	UpdateQuota(ctx context.Context, id, quota, version int) (model.Course, error)
	// ListEnrolledUserIDs mengembalikan id mahasiswa yang terdaftar di
	// sebuah kelas. Dipakai fan-out event kuota: satu baris outbox per user.
	ListEnrolledUserIDs(ctx context.Context, courseID int) ([]int, error)
}

const courseColumns = `id, code, name, credits, quota, enrolled_count, version, created_at`

type coursePostgresRepository struct{ db DBTX }

// NewCourseRepository menerima DBTX. Pada main.go yang dikirim adalah
// pool, sehingga repository ini bekerja di luar transaction sampai
// WithTx dipanggil.
func NewCourseRepository(db DBTX) CourseRepository {
	return &coursePostgresRepository{db: db}
}

func (r *coursePostgresRepository) WithTx(tx DBTX) CourseRepository {
	return &coursePostgresRepository{db: tx}
}

func scanCourse(row pgx.Row) (model.Course, error) {
	var c model.Course
	err := row.Scan(&c.ID, &c.Code, &c.Name, &c.Credits, &c.Quota,
		&c.EnrolledCount, &c.Version, &c.CreatedAt)
	return c, err
}

func (r *coursePostgresRepository) collect(rows pgx.Rows, err error) ([]model.Course, error) {
	if err != nil {
		return nil, fmt.Errorf("mengambil daftar kelas: %w", err)
	}
	defer rows.Close()
	result := []model.Course{}
	for rows.Next() {
		c, err := scanCourse(rows)
		if err != nil {
			return nil, fmt.Errorf("membaca row kelas: %w", err)
		}
		result = append(result, c)
	}
	return result, rows.Err()
}

func (r *coursePostgresRepository) FindAll(ctx context.Context) ([]model.Course, error) {
	return r.collect(r.db.Query(ctx,
		"SELECT "+courseColumns+" FROM courses ORDER BY code"))
}

func (r *coursePostgresRepository) FindByID(ctx context.Context, id int) (model.Course, error) {
	c, err := scanCourse(r.db.QueryRow(ctx,
		"SELECT "+courseColumns+" FROM courses WHERE id = $1", id))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Course{}, ErrNotFound
		}
		return model.Course{}, fmt.Errorf("mengambil kelas: %w", err)
	}
	return c, nil
}

func (r *coursePostgresRepository) FindByStudent(ctx context.Context, userID int) ([]model.Course, error) {
	return r.collect(r.db.Query(ctx,
		`SELECT c.id, c.code, c.name, c.credits, c.quota, c.enrolled_count, c.version, c.created_at
		 FROM courses c
		 JOIN enrollments e ON e.course_id = c.id
		 WHERE e.user_id = $1
		 ORDER BY c.code`, userID))
}

func (r *coursePostgresRepository) InsertEnrollment(ctx context.Context, courseID, userID int) error {
	_, err := r.db.Exec(ctx,
		"INSERT INTO enrollments (course_id, user_id) VALUES ($1, $2)", courseID, userID)
	if err != nil {
		if pgErrorCode(err) == codeUniqueViolation {
			return ErrDuplicate
		}
		return fmt.Errorf("mencatat pendaftaran: %w", err)
	}
	return nil
}

// LockStudent mengunci row milik satu mahasiswa sampai transaction selesai.
// Row users dipakai sebagai "gembok KRS": transaction lain milik mahasiswa
// YANG SAMA harus antre. Mahasiswa lain tidak terpengaruh.
// Tanpa FOR UPDATE, SELECT ini tidak mengunci apa pun.
func (r *coursePostgresRepository) LockStudent(ctx context.Context, userID int) error {
	var id int
	err := r.db.QueryRow(ctx,
		"SELECT id FROM users WHERE id = $1 FOR UPDATE", userID).Scan(&id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return fmt.Errorf("mengunci data mahasiswa: %w", err)
	}
	return nil
}

func (r *coursePostgresRepository) SumCredits(ctx context.Context, userID int) (int, error) {
	var total int
	err := r.db.QueryRow(ctx,
		`SELECT COALESCE(SUM(c.credits), 0)
		 FROM enrollments e
		 JOIN courses c ON c.id = e.course_id
		 WHERE e.user_id = $1`, userID).Scan(&total)
	if err != nil {
		return 0, fmt.Errorf("menghitung SKS: %w", err)
	}
	return total, nil
}

// IncrementEnrolled mengambil satu kursi secara ATOMIK: pemeriksaan kuota
// dan penambahan peserta terjadi dalam satu UPDATE.
func (r *coursePostgresRepository) IncrementEnrolled(ctx context.Context, courseID int) (model.Course, error) {
	c, err := scanCourse(r.db.QueryRow(ctx,
		`UPDATE courses SET enrolled_count = enrolled_count + 1
		 WHERE id = $1 AND enrolled_count < quota
		 RETURNING `+courseColumns, courseID))
	if err == nil {
		return c, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return model.Course{}, fmt.Errorf("menambah peserta: %w", err)
	}
	// Tidak ada row yang berubah: kelas tidak ada, atau sudah penuh.
	if _, findErr := r.FindByID(ctx, courseID); findErr != nil {
		return model.Course{}, findErr
	}
	return model.Course{}, ErrCourseFull
}

func (r *coursePostgresRepository) DecrementEnrolled(ctx context.Context, courseID int) (model.Course, error) {
	c, err := scanCourse(r.db.QueryRow(ctx,
		`UPDATE courses SET enrolled_count = enrolled_count - 1
		 WHERE id = $1
		 RETURNING `+courseColumns, courseID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.Course{}, ErrNotFound
		}
		return model.Course{}, fmt.Errorf("mengurangi peserta: %w", err)
	}
	return c, nil
}

// DeleteEnrollment menghapus pendaftaran, lalu MEMERIKSA apakah memang ada
// yang terhapus. DELETE yang tidak menemukan row bukan error menurut
// PostgreSQL — sukses dengan nol row — sehingga tanpa pemeriksaan
// RowsAffected, counter kelas akan dikurangi untuk pendaftaran yang
// tidak ada.
func (r *coursePostgresRepository) DeleteEnrollment(ctx context.Context, courseID, userID int) error {
	tag, err := r.db.Exec(ctx,
		"DELETE FROM enrollments WHERE course_id = $1 AND user_id = $2", courseID, userID)
	if err != nil {
		return fmt.Errorf("menghapus pendaftaran: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotEnrolled
	}
	return nil
}

// LockCourses mengunci beberapa kelas sekaligus, SELALU urut id menaik
// (apa pun urutan argumennya) — inilah yang mencegah deadlock: dua
// transaction yang mengunci kelas yang sama selalu antre dengan urutan
// yang sama, jadi tidak ada yang menunggu satu sama lain.
func (r *coursePostgresRepository) LockCourses(ctx context.Context, ids ...int) error {
	rows, err := r.db.Query(ctx,
		"SELECT id FROM courses WHERE id = ANY($1) ORDER BY id FOR UPDATE", ids)
	if err != nil {
		return fmt.Errorf("mengunci kelas: %w", err)
	}
	defer rows.Close()
	found := 0
	for rows.Next() {
		found++
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("mengunci kelas: %w", err)
	}
	if found != len(ids) {
		return ErrNotFound
	}
	return nil
}

// UpdateQuota menerapkan optimistic locking: tidak ada kunci selama admin
// mengisi form; UPDATE hanya berhasil bila version masih sama, dan setiap
// penyimpanan yang berhasil menaikkan version — tanpa itu, dua admin yang
// menyimpan dengan version yang sama akan lolos berdua.
func (r *coursePostgresRepository) UpdateQuota(ctx context.Context, id, quota, version int) (model.Course, error) {
	c, err := scanCourse(r.db.QueryRow(ctx,
		`UPDATE courses SET quota = $1::int, version = version + 1
		 WHERE id = $2 AND version = $3 AND $1::int >= enrolled_count
		 RETURNING `+courseColumns, quota, id, version))
	if err == nil {
		return c, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return model.Course{}, fmt.Errorf("mengubah kuota: %w", err)
	}
	current, findErr := r.FindByID(ctx, id)
	if findErr != nil {
		return model.Course{}, findErr
	}
	if current.Version != version {
		return model.Course{}, ErrVersionConflict
	}
	if quota < current.EnrolledCount {
		return model.Course{}, ErrQuotaBelowFilled
	}
	return model.Course{}, ErrNotFound
}

// ListEnrolledUserIDs mengembalikan daftar id mahasiswa yang terdaftar di
// sebuah kelas. Urutan id menaik agar fan-out deterministik. Dipakai
// CourseService.UpdateQuota untuk mencatat satu baris outbox per user.
func (r *coursePostgresRepository) ListEnrolledUserIDs(ctx context.Context, courseID int) ([]int, error) {
	rows, err := r.db.Query(ctx,
		"SELECT user_id FROM enrollments WHERE course_id = $1 ORDER BY user_id", courseID)
	if err != nil {
		return nil, fmt.Errorf("mengambil pendaftar kelas: %w", err)
	}
	defer rows.Close()

	ids := []int{}
	for rows.Next() {
		var id int
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("membaca pendaftar: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
