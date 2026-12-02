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
		return helper.Internal(err)
	}
	// 200 + pesan; data kosong diizinkaan (bukan error).
	return helper.Success(c, fiber.StatusOK, "daftar user berhasil diambil", users)
}

// ListUsersCursor: GET /admin/users/cursor — daftar user dengan
// keyset pagination + content negotiation JSON/CSV.
func (s *AdminService) ListUsersCursor(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	// Format dipilih SEBELUM query dijalankan. Bila client meminta
	// format yang tidak dapat kita hasilkan, tidak ada gunanya membebani
	// database untuk hasil yang akan dibuang.
	format, err := helper.Negotiate(c, helper.FormatJSON, helper.FormatCSV)
	if err != nil {
		return err
	}

	q, err := helper.ParseCursorQuery(c)
	if err != nil {
		return err
	}

	rows, err := s.users.FindAfterCursor(ctx, q)
	if err != nil {
		return helper.Internal(err)
	}

	// Baris tambahan hasil limit+1 dipotong di sini. Ia hanya penanda
	// bahwa masih ada halaman berikutnya, bukan bagian dari halaman ini.
	hasMore := len(rows) > q.Limit
	if hasMore {
		rows = rows[:q.Limit]
	}

	if format == helper.FormatCSV {
		return helper.WriteUsersCSV(c, rows)
	}

	meta := &model.CursorMeta{Limit: q.Limit, HasMore: hasMore}
	if hasMore && len(rows) > 0 {
		last := rows[len(rows)-1]
		meta.NextCursor = helper.EncodeCursor(last.CreatedAt, last.ID)
	}
	return helper.SuccessCursor(c, "daftar user berhasil diambil", rows, meta)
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
		return helper.BadRequest("id harus berupa angka positif")
	}
	var req model.UpdateRoleRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	req.Role = strings.TrimSpace(req.Role)
	if !validRoles[req.Role] {
		return helper.BadRequest(
			"role harus 'user' atau 'admin'")
	}

	// Ambil identitas pemanggil; tolak bila operator = target.
	operator, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("belum terautentikasi")
	}
	if operator.UserID == id {
		return helper.Conflict(
			"tidak dapat mengubah role akun Anda sendiri")
	}

	updated, err := s.users.UpdateRole(ctx, id, req.Role)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.NotFound("user tidak ditemukan")
		}
		return helper.Internal(err)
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
		return helper.BadRequest("id harus berupa angka positif")
	}
	var req model.SetActiveRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	if req.IsActive == nil {
		return helper.BadRequest("field isActive wajib diisi")
	}

	operator, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("belum terautentikasi")
	}
	if operator.UserID == id {
		return helper.Conflict(
			"tidak dapat menonaktifkan akun Anda sendiri")
	}

	updated, err := s.users.SetActive(ctx, id, *req.IsActive)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return helper.NotFound("user tidak ditemukan")
		}
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "status berhasil diubah", updated)
}
