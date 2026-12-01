// Middleware otorisasi: memeriksa ROLE pengguna yang sudah terautentikasi
// (oleh middleware.RequireAuth di depannya) sebelum handler dijalankan.
// Urutan pemasangan penting: RequireAuth SEBELUM RequireRole — tanpa
// token valid tidak ada yang bisa dibaca untuk memeriksa role.
package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"api-students/helper"
)

// RequireRole membatasi route pada pengguna dengan role tertentu.
// Contoh: RequireRole("admin") menolak semua user selain admin dengan 403.
// Bila beberapa role boleh, ulangi pemanggilan (middleware terpisah)
// atau buat variant RequireAnyRole; untuk mata kuliah, satu role saja
// sudah mencukupi dan lebih mudah diaudit.
//
// Middleware ini TIDAK membaca database: role terbaca dari Locals
// yang diisi RequireAuth (datanya berasal dari claim JWT yang
// ditandatangani). Jadi setiap request tetap ringan — satu kali
// verifikasi JWT di RequireAuth, satu kali perbandingan string di sini.
func RequireRole(roles ...string) fiber.Handler {
	allowed := map[string]bool{}
	for _, r := range roles {
		allowed[r] = true
	}
	return func(c *fiber.Ctx) error {
		// ok=false berarti RequireAuth tidak dipasang di depan
		// (route salah rakit) — jawab 401, bukan 403: dari sudut
		// pandang client, "anda belum terautentikasi" lebih tepat.
		authUser, ok := helper.CurrentUser(c)
		if !ok {
			return helper.Fail(c, fiber.StatusUnauthorized,
				"belum terautentikasi; pasang RequireAuth sebelum RequireRole")
		}
		if !allowed[authUser.Role] {
			// 403 (Forbidden) vs 401 (Unauthorized): 401 berarti
			// kredensial salah/kosong; 403 berarti kredensial TAPI
			// hak akses tidak cukup. Membedakan keduanya penting
			// agar client tahu harus login ulang atau tidak.
			return helper.Fail(c, fiber.StatusForbidden,
				"akses ditolak: memerlukan role "+joinRoles(roles))
		}
		return c.Next()
	}
}

// joinRoles menggabungkan daftar role untuk pesan error, contoh
// "admin" atau "admin,superadmin" — lebih informatif dari daftar
// yang dikirim programmer.
func joinRoles(roles []string) string {
	return strings.Join(roles, ",")
}
