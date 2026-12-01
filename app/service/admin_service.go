// AdminService: handler untuk operasi manajemen user oleh admin.
// Dipasang di belakang middleware.RequireAuth + RequireRole("admin")
// di route.go — jadi file ini TIDAK perlu memeriksa role lagi,
// cukup mempercayakan hasil middleware.
package service

import (
	"errors"
	"strings"

	"github.com/gofiber/fiber/v2"

	"api-students/app/model"
	"api-students/app/repository"
	"api-students/helper"
)

// validRoles: daftar role yang boleh diberikan lewat API.
// Constraint CHECK di database juga mengunci nilai yang sama —
// layer service menolak lebih dulu agar pesan error lebih ramah.
var validRoles = map[string]bool{
	"user":  true,
	"admin": true,
}

// AdminService menerima interface UserRepository.
type AdminService struct {
	users repository.UserRepository
}

func NewAdminService(users repository.UserRepository) *AdminService {
	return &AdminService{users: users}
}

// ListUsers: GET /admin/users — kembalikan seluruh user.
// Password tidak keluar karena model.User menandai field itu
// dengan json:"-"; di sini kita hanya mengembalikan slice.
func (s *AdminService) ListUsers(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	users, err := s.users.FindAll(ctx)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError,
			"gagal mengambil daftar user")
	}
	// 200 + pesan; data kosong diizinkaan (bukan error).
	return helper.Success(c, fiber.StatusOK, "daftar user berhasil diambil", users)
}

// UpdateRole: PUT /admin/users/:id/role — ubah role satu user.
// Aturan: role harus 'user' atau 'admin'; admin TIDAK boleh
// mengubah role dirinya sendiri (mencegah admin menurunkan
// dirinya sendiri ke user sehingga kehilangan akses).
func (s *AdminService) UpdateRole(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, ok := helper.ParamID(c)
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	var req model.UpdateRoleRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	req.Role = strings.TrimSpace(req.Role)
	if !validRoles[req.Role] {
		return helper.Fail(c, fiber.StatusBadRequest,
			"role harus 'user' atau 'admin'")
	}

	// Ambil identitas pemanggil; tolak bila operator = target.
	operator, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Fail(c, fiber.StatusUnauthorized, "belum terautentikasi")
	}
	if operator.UserID == id {
		return helper.Fail(c, fiber.StatusConflict,
			"tidak dapat mengubah role akun Anda sendiri")
	}

	updated, err := s.users.UpdateRole(ctx, id, req.Role)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.Fail(c, fiber.StatusNotFound, "user tidak ditemukan")
		}
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal mengubah role")
	}
	return helper.Success(c, fiber.StatusOK, "role berhasil diubah", updated)
}

// SetActive: PUT /admin/users/:id/active — salin/aktifkan user.
// Aturan sama dengan UpdateRole: tidak boleh untuk akun sendiri.
func (s *AdminService) SetActive(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	id, ok := helper.ParamID(c)
	if !ok {
		return helper.Fail(c, fiber.StatusBadRequest, "id harus berupa angka positif")
	}
	var req model.SetActiveRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if req.IsActive == nil {
		return helper.Fail(c, fiber.StatusBadRequest, "field isActive wajib diisi")
	}

	operator, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Fail(c, fiber.StatusUnauthorized, "belum terautentikasi")
	}
	if operator.UserID == id {
		return helper.Fail(c, fiber.StatusConflict,
			"tidak dapat menonaktifkan akun Anda sendiri")
	}

	updated, err := s.users.SetActive(ctx, id, *req.IsActive)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.Fail(c, fiber.StatusNotFound, "user tidak ditemukan")
		}
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal mengubah status")
	}
	return helper.Success(c, fiber.StatusOK, "status berhasil diubah", updated)
}
