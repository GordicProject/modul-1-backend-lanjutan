package helper

import (
	"github.com/gofiber/fiber/v2"

	"api-students/app/model"
)

// LocalsAuthUser adalah kunci di Locals request yang dipakai
// middleware.RequireAuth untuk menyimpan model.AuthUser.
// Dipakai konstanta agar tidak salah ketik string.
const LocalsAuthUser = "authUser"

// CurrentUser membaca model.AuthUser yang disimpan oleh middleware.
// Mengembalikan (AuthUser, false) bila middleware belum dipasang
// atau token tidak valid — handler wajib memeriksa ok dan menjawab
// 401 bila false.
func CurrentUser(c *fiber.Ctx) (model.AuthUser, bool) {
	user, ok := c.Locals(LocalsAuthUser).(model.AuthUser)
	return user, ok
}
