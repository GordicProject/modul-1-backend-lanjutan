// SupervisorService menjalankan business rules pembimbing tugas akhir.
//
// Sama seperti CourseService: repository hanya menjalankan SQL; keputusan
// "masih ada slot?", "sudah dibimbing?" ada di sini; transaction dibuka
// oleh service lewat TxManager.
package service

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	"api-students/app/model"
	"api-students/app/repository"
	"api-students/helper"
)

type SupervisorService struct {
	supervisors repository.SupervisorRepository
	tx          *repository.TxManager
}

func NewSupervisorService(supervisors repository.SupervisorRepository, tx *repository.TxManager) *SupervisorService {
	return &SupervisorService{supervisors: supervisors, tx: tx}
}

// Get godoc
//
// @Summary Detail supervisor beserta mahasiswanya (admin)
// @Description Membutuhkan role admin.
// @Tags supervisors
// @Produce json
// @Param id path int true "ID supervisor"
// @Success 200 {object} model.WebResponse
// @Failure 400 {object} model.ErrorResponse "ID bukan angka positif"
// @Failure 401 {object} model.ErrorResponse
// @Failure 403 {object} model.ErrorResponse "Role bukan admin"
// @Failure 404 {object} model.ErrorResponse "Supervisor tidak ditemukan"
// @Security BearerAuth
// @Router /supervisors/{id} [get]
func (s *SupervisorService) Get(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id harus berupa angka positif")
	}
	sv, err := s.supervisors.FindByID(ctx, id)
	if err != nil {
		return translateSupervisorError(err)
	}
	students, err := s.supervisors.FindStudents(ctx, id)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "supervisor ditemukan", fiber.Map{
		"supervisor": sv,
		"students":   students,
	})
}

// Assign godoc
//
// @Summary Menunjuk mahasiswa ke supervisor (admin)
// @Description Mengambil satu slot dengan UPDATE bersyarat atomik. Membutuhkan role admin.
// @Tags supervisors
// @Accept json
// @Produce json
// @Param id path int true "ID supervisor"
// @Param body body model.AssignRequest true "Mahasiswa yang ditunjuk"
// @Success 200 {object} model.WebResponse{data=model.Supervisor}
// @Failure 400 {object} model.ErrorResponse
// @Failure 401 {object} model.ErrorResponse
// @Failure 403 {object} model.ErrorResponse "Role bukan admin"
// @Failure 404 {object} model.ErrorResponse "Supervisor tidak ditemukan"
// @Failure 409 {object} model.ErrorResponse "SUPERVISOR_FULL atau ALREADY_SUPERVISED"
// @Failure 422 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /supervisors/{id}/assign [post]
func (s *SupervisorService) Assign(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	supervisorID, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id harus berupa angka positif")
	}
	var req model.AssignRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	var updated model.Supervisor
	err := s.tx.WithTx(ctx, func(tx repository.DBTX) error {
		repo := s.supervisors.WithTx(tx)

		if err := repo.LockSupervisor(ctx, supervisorID); err != nil {
			return err
		}
		if _, err := repo.FindByID(ctx, supervisorID); err != nil {
			return err
		}
		var err error
		updated, err = repo.IncrementSupervised(ctx, supervisorID)
		if err != nil {
			return err
		}
		return repo.InsertSupervision(ctx, supervisorID, req.StudentUserID)
	})
	if err != nil {
		return translateSupervisorError(err)
	}
	return helper.Success(c, fiber.StatusOK, "mahasiswa berhasil dibimbing", updated)
}

// ---------- POST /supervisors/switch ----------
//
// Pindah pembimbing harus atomik: bila pembimbing tujuan penuh,
// mahasiswa TETAP pada pembimbing lama — bukan keluar dari yang lama
// tanpa masuk ke yang baru.
//
// Urutan langkah:
//  1. Kunci kedua baris supervisor urut id menaik (cegah deadlock
//     antar request serentak berlawanan arah).
//  2. Ambil slot di tujuan LEBIH DULU (IncrementSupervised). Bila
//     penuh, relasi lama belum dihapus — mahasiswa tetap di lama.
//  3. Catat relasi baru + hapus relasi lama + kurangi counter lama.
//  4. UNIQUE(supervisor_id,user_id) di tujuan membuat mahasiswa yang
//     sudah ada di tujuan gagal dengan ALREADY_SUPERVISED.
//
// Switch godoc
//
// @Summary Pindahkan mahasiswa antar supervisor (admin)
// @Description Keluar dari supervisor lama dan masuk ke yang baru sebagai satu tindakan. Bila supervisor tujuan penuh, mahasiswa tetap di yang lama. Membutuhkan role admin.
// @Tags supervisors
// @Accept json
// @Produce json
// @Param body body model.SwitchRequest true "Supervisor asal, tujuan, dan mahasiswa"
// @Success 200 {object} model.WebResponse{data=model.Supervisor}
// @Failure 400 {object} model.ErrorResponse "Body bukan JSON yang valid"
// @Failure 401 {object} model.ErrorResponse
// @Failure 403 {object} model.ErrorResponse "Role bukan admin"
// @Failure 409 {object} model.ErrorResponse "SUPERVISOR_FULL, NOT_SUPERVISED, atau ALREADY_SUPERVISED"
// @Failure 422 {object} model.ErrorResponse "Validasi gagal; to_supervisor_id tidak boleh sama dengan from_supervisor_id"
// @Security BearerAuth
// @Router /supervisors/switch [post]
func (s *SupervisorService) Switch(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.SwitchRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}
	if req.FromSupervisorID == req.ToSupervisorID {
		return helper.Validation(map[string]string{
			"to_supervisor_id": "tidak boleh sama dengan from_supervisor_id",
		})
	}

	var joined model.Supervisor
	err := s.tx.WithTx(ctx, func(tx repository.DBTX) error {
		repo := s.supervisors.WithTx(tx)

		// Kunci kedua baris urut id menaik.
		first, second := req.FromSupervisorID, req.ToSupervisorID
		if first > second {
			first, second = second, first
		}
		if err := repo.LockSupervisor(ctx, first); err != nil {
			return err
		}
		if err := repo.LockSupervisor(ctx, second); err != nil {
			return err
		}
		// Hapus relasi lama + kurangi counter lama.
		// Dengan UNIQUE(user_id), mahasiswa hanya bisa ada di SATU
		// supervisi, jadi hapus dulu baru insert ke tujuan.
		if err := repo.DeleteSupervision(ctx, req.FromSupervisorID, req.StudentUserID); err != nil {
			return err
		}
		if _, err := repo.DecrementSupervised(ctx, req.FromSupervisorID); err != nil {
			return err
		}
		// Ambil slot di tujuan. Bila penuh, error ini memicu rollback
		// seluruh transaksi sehingga relasi lama tetap utuh.
		var err error
		joined, err = repo.IncrementSupervised(ctx, req.ToSupervisorID)
		if err != nil {
			return err
		}
		return repo.InsertSupervision(ctx, req.ToSupervisorID, req.StudentUserID)
	})
	if err != nil {
		return translateSupervisorError(err)
	}
	return helper.Success(c, fiber.StatusOK, "berhasil pindah pembimbing", joined)
}

// UpdateQuota godoc
//
// @Summary Mengubah kuota supervisor (admin)
// @Description Optimistic locking: kirim version yang terakhir dilihat. Membutuhkan role admin.
// @Tags supervisors
// @Accept json
// @Produce json
// @Param id path int true "ID supervisor"
// @Param body body model.UpdateSupervisorQuotaRequest true "Kuota baru dan version"
// @Success 200 {object} model.WebResponse{data=model.Supervisor}
// @Failure 400 {object} model.ErrorResponse
// @Failure 401 {object} model.ErrorResponse
// @Failure 403 {object} model.ErrorResponse "Role bukan admin"
// @Failure 404 {object} model.ErrorResponse "Supervisor tidak ditemukan"
// @Failure 409 {object} model.ErrorResponse "VERSION_CONFLICT atau QUOTA_BELOW_SUPERVISED"
// @Failure 422 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /supervisors/{id} [patch]
func (s *SupervisorService) UpdateQuota(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, valid := helper.ParamID(c)
	if !valid {
		return helper.BadRequest("id harus berupa angka positif")
	}
	var req model.UpdateSupervisorQuotaRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}
	updated, err := s.supervisors.UpdateQuota(ctx, id, req.Quota, req.Version)
	if err != nil {
		return translateSupervisorError(err)
	}
	return helper.Success(c, fiber.StatusOK, "kuota supervisor berhasil diubah", updated)
}

// translateSupervisorError memetakan kegagalan ke response 409 dengan
// kode spesifik.
func translateSupervisorError(err error) error {
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return helper.NotFound("supervisor tidak ditemukan")
	case errors.Is(err, repository.ErrSupervisorFull):
		return helper.NewError(fiber.StatusConflict, "SUPERVISOR_FULL",
			"kuota pembimbing sudah penuh")
	case errors.Is(err, repository.ErrDuplicate):
		return helper.NewError(fiber.StatusConflict, "ALREADY_SUPERVISED",
			"mahasiswa sudah dibimbing pembimbing ini")
	case errors.Is(err, repository.ErrNotSupervised):
		return helper.NewError(fiber.StatusConflict, "NOT_SUPERVISED",
			"mahasiswa tidak dibimbing pembimbing ini")
	case errors.Is(err, repository.ErrVersionConflict):
		return helper.NewError(fiber.StatusConflict, "VERSION_CONFLICT",
			"data supervisor sudah diubah pihak lain, muat ulang lalu coba lagi")
	case errors.Is(err, repository.ErrQuotaBelowFilled):
		return helper.NewError(fiber.StatusConflict, "QUOTA_BELOW_SUPERVISED",
			"kuota tidak boleh lebih kecil dari jumlah bimbingan saat ini")
	default:
		return helper.Internal(err)
	}
}
