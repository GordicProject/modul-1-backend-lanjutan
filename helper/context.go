package helper

import (
	"github.com/gofiber/fiber/v2"

	"api-students/app/model"
)

// LocalsRequestID adalah kunci di Locals yang dipakai middleware
// requestid untuk menyimpan ID unik satu request.
const LocalsRequestID = "requestid"

// RequestID mengembalikan ID unik request ini, dipasang oleh
// middleware requestid. Dipakai ErrorHandler untuk mengaitkan
// response kegagalan dengan baris log yang sesuai.
func RequestID(c *fiber.Ctx) string {
	id, _ := c.Locals(LocalsRequestID).(string)
	return id
}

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
