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

// ListCursor: GET /students/cursor — daftar student dengan keyset
// pagination + content negotiation JSON/CSV.
//
// Baris limit+1 yang berlebih dipotong di sini; meta next_cursor
// hanya diisi bila masih ada halaman berikutnya. Format CSV tidak
// membawa meta (cursor tersirat di baris terakhir).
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
