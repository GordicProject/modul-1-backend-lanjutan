// Service memegang dua peran sekaligus pada struktur baku mata kuliah:
// menerima *fiber.Ctx (peran controller) dan menjalankan business rules
// (peran use case). Business rules-nya dipanggil dari file
// student_rules.go, bukan ditulis ulang di sini.
package service

import (
	"errors"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v2"

	"api-students/app/model"
	"api-students/app/repository"
	"api-students/helper"
)

// StudentService menerima INTERFACE repository, bukan struct konkret.
type StudentService struct {
	repo repository.StudentRepository
}

// NewStudentService menerima interface, bukan implementasi.
func NewStudentService(repo repository.StudentRepository) *StudentService {
	return &StudentService{repo: repo}
}

// List godoc
//
// @Summary Daftar student (pagination offset)
// @Description Filter search, is_active, grade_min, grade_max; urut sort (id|nim|name|grade) asc|desc; limit maksimal 100.
// @Tags students
// @Produce json
// @Param page query int false "Nomor halaman (default 1)"
// @Param limit query int false "Banyak baris per halaman, maks 100 (default 10)"
// @Param search query string false "Cari NIM/nama"
// @Param sort query string false "Field urut: id, nim, name, grade (default id)"
// @Param order query string false "Arah urut: asc atau desc (default asc)"
// @Param is_active query bool false "Filter status aktif"
// @Param grade_min query number false "Filter nilai minimum"
// @Param grade_max query number false "Filter nilai maksimum"
// @Success 200 {object} model.WebResponse
// @Failure 401 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /students [get]
func (s *StudentService) List(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	q := helper.ParseListQuery(c)
	students, total, err := s.repo.FindAll(ctx, q)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.SuccessList(c, "daftar student berhasil diambil", students, &model.Meta{
		Page:       q.Page,
		Limit:      q.Limit,
		Total:      total,
		TotalPages: CountTotalPages(total, q.Limit),
	})
}

// ListCursor godoc
//
// @Summary Daftar student (pagination cursor + CSV)
// @Description Keyset pagination. Content negotiation: Accept text/csv menjawab CSV tanpa meta; selain itu JSON dengan meta cursor.
// @Tags students
// @Accept json
// @Produce json
// @Param limit query int false "Banyak baris, maks 100 (default 20)"
// @Param cursor query string false "Kursor dari meta.next_cursor halaman sebelumnya"
// @Param search query string false "Cari NIM/nama"
// @Param is_active query bool false "Filter status aktif"
// @Success 200 {object} model.WebResponse
// @Failure 401 {object} model.ErrorResponse
// @Failure 400 {object} model.ErrorResponse "cursor/limit/is_active tidak valid"
// @Security BearerAuth
// @Router /students/cursor [get]
func (s *StudentService) ListCursor(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	format, err := helper.Negotiate(c, helper.FormatJSON, helper.FormatCSV)
	if err != nil {
		return err
	}

	q, err := helper.ParseCursorQuery(c)
	if err != nil {
		return err
	}

	rows, err := s.repo.FindAfterCursor(ctx, q)
	if err != nil {
		return helper.Internal(err)
	}

	hasMore := len(rows) > q.Limit
	if hasMore {
		rows = rows[:q.Limit]
	}

	if format == helper.FormatCSV {
		return helper.WriteStudentsCSV(c, rows)
	}

	meta := &model.CursorMeta{Limit: q.Limit, HasMore: hasMore}
	if hasMore && len(rows) > 0 {
		last := rows[len(rows)-1]
		meta.NextCursor = helper.EncodeCursor(last.CreatedAt, last.ID)
	}
	return helper.SuccessCursor(c, "daftar student berhasil diambil", rows, meta)
}

// Get godoc
//
// @Summary Detail satu student
// @Tags students
// @Produce json
// @Param id path int true "ID student"
// @Success 200 {object} model.WebResponse{data=model.Student}
// @Failure 400 {object} model.ErrorResponse "ID bukan angka positif"
// @Failure 401 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse "Student tidak ditemukan"
// @Security BearerAuth
// @Router /students/{id} [get]
func (s *StudentService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id harus berupa angka positif")
	}
	st, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return translateError(err)
	}
	return helper.Success(c, fiber.StatusOK, "student ditemukan", st)
}

// Create godoc
//
// @Summary Membuat student baru
// @Tags students
// @Accept json
// @Produce json
// @Param body body model.CreateStudentRequest true "Data student"
// @Success 201 {object} model.WebResponse{data=model.Student}
// @Header 201 {string} Location "URL student yang baru dibuat"
// @Failure 400 {object} model.ErrorResponse "Body bukan JSON yang valid"
// @Failure 401 {object} model.ErrorResponse
// @Failure 409 {object} model.ErrorResponse "NIM sudah terdaftar"
// @Failure 422 {object} model.ErrorResponse "Validasi gagal; detail per field ada di fields"
// @Security BearerAuth
// @Router /students [post]
func (s *StudentService) Create(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.CreateStudentRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	req.NIM = strings.TrimSpace(req.NIM)
	req.Name = strings.TrimSpace(req.Name)

	// Validasi deklaratif: aturan sudah tertulis sebagai tag pada
	// model.CreateStudentRequest; di sini tinggal memapikannya.
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	// Nilai bawaan: grade 0, isActive false bila tak dikirim.
	isActive := false
	if req.IsActive != nil {
		isActive = *req.IsActive
	}
	created, err := s.repo.Create(ctx, model.Student{
		NIM:      req.NIM,
		Name:     req.Name,
		Grade:    req.Grade,
		IsActive: isActive,
	})
	if err != nil {
		return translateError(err)
	}
	return helper.Created(c, "student berhasil dibuat", created,
		"/api/v1/students/"+strconv.Itoa(created.ID))
}

// Replace godoc
//
// @Summary Mengganti seluruh data student
// @Tags students
// @Accept json
// @Produce json
// @Param id path int true "ID student"
// @Param body body model.ReplaceStudentRequest true "Data lengkap (NIM dan name wajib)"
// @Success 200 {object} model.WebResponse{data=model.Student}
// @Failure 400 {object} model.ErrorResponse
// @Failure 401 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse "Student tidak ditemukan"
// @Failure 409 {object} model.ErrorResponse "NIM dipakai student lain"
// @Failure 422 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /students/{id} [put]
func (s *StudentService) Replace(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id harus berupa angka positif")
	}
	var req model.ReplaceStudentRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	req.NIM = strings.TrimSpace(req.NIM)
	req.Name = strings.TrimSpace(req.Name)
	// Validasi deklaratif (tag pada model.ReplaceStudentRequest).
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}
	updated, err := s.repo.Update(ctx, model.Student{
		ID:       id,
		NIM:      req.NIM,
		Name:     req.Name,
		Grade:    req.Grade,
		IsActive: req.IsActive,
	})
	if err != nil {
		return translateError(err)
	}
	return helper.Success(c, fiber.StatusOK, "student berhasil diganti seluruhnya", updated)
}

// Patch godoc
//
// @Summary Mengubah sebagian field student
// @Description Field yang tidak dikirim tidak diubah; body tanpa satu pun field yang dikenal ditolak 400.
// @Tags students
// @Accept json
// @Produce json
// @Param id path int true "ID student"
// @Param body body model.PatchStudentRequest true "Field yang diubah (minimal satu)"
// @Success 200 {object} model.WebResponse{data=model.Student}
// @Failure 400 {object} model.ErrorResponse "Body tidak valid atau tidak ada field yang diubah"
// @Failure 401 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse
// @Failure 409 {object} model.ErrorResponse "NIM dipakai student lain"
// @Failure 422 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /students/{id} [patch]
func (s *StudentService) Patch(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id harus berupa angka positif")
	}
	var req model.PatchStudentRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	if IsEmptyPatch(req) {
		return helper.BadRequest("tidak ada field yang diubah")
	}
	// Validasi deklaratif (tag pada model.PatchStudentRequest).
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}
	// Business rules PATCH: hapus field yang tidak dikirim.
	// Penggabungan field non-nil ke data lama terjadi di
	// repository.UpdatePartial (satu UPDATE ... SET, tanpa SELECT
	// tambahan), jadi di sini tidak ada entity yang perlu dirakit.
	if _, err := s.repo.FindByID(ctx, id); err != nil {
		return translateError(err)
	}
	// Field yang dikirim diteruskan ke repository; field tak dikirim
	// memakai nilai current yang sudah ada.
	result, err := s.repo.UpdatePartial(ctx, id, req)
	if err != nil {
		return translateError(err)
	}
	return helper.Success(c, fiber.StatusOK, "student berhasil diperbarui sebagian", result)
}

// Delete godoc
//
// @Summary Menghapus student
// @Tags students
// @Produce json
// @Param id path int true "ID student"
// @Success 204 "Berhasil dihapus; tanpa body"
// @Failure 400 {object} model.ErrorResponse "ID bukan angka positif"
// @Failure 401 {object} model.ErrorResponse
// @Failure 404 {object} model.ErrorResponse "Student tidak ditemukan"
// @Security BearerAuth
// @Router /students/{id} [delete]
func (s *StudentService) Delete(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id harus berupa angka positif")
	}
	if err := s.repo.Delete(ctx, id); err != nil {
		return translateError(err)
	}
	return helper.NoContent(c)
}

// translateError memetakan error milik repository menjadi *AppError.
// Fail closed: error tak dikenal diterjemahkan sebagai
// helper.Internal(err) sehingga tidak pernah menjadi sukses/200.
func translateError(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return helper.NotFound("student tidak ditemukan")
	case errors.Is(err, repository.ErrDuplicate):
		return helper.Conflict("nim sudah terdaftar")
	default:
		return helper.Internal(err)
	}
}
