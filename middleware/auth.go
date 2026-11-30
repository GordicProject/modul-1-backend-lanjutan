// Middleware autentikasi: memeriksa access token (JWT) dari header
// Authorization, menyimpan identitas di Locals, dan membatasi
// kecepatan login per IP.
package middleware

import (
	"errors"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/limiter"

	"api-students/helper"
)

// RequireAuth memeriksa access token pada header
// "Authorization: Bearer <token>" dan menyimpan model.AuthUser di
// Locals. Handler di belakangnya membaca lewat helper.CurrentUser.
//
// Dipasang per grup route (mis. /students), bukan global.
func RequireAuth(jwtManager *helper.JWTManager) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token, err := bearerToken(c)
		if err != nil {
			// WWW-Authenticate adalah header baku yang menyertai 401
			// — memberitahu client bahwa Bearer diperlukan.
			c.Set("WWW-Authenticate", `Bearer realm="api"`)
			return helper.Fail(c, fiber.StatusUnauthorized,
				"header Authorization tidak ada atau salah bentuk")
		}

		authUser, err := jwtManager.Parse(token)
		if err != nil {
			c.Set("WWW-Authenticate", `Bearer realm="api"`)
			// Membedakan "kedaluwarsa" dan "tidak valid" di sini
			// AMAN karena keduanya terjadi pada request yang sudah
			// memakai token (bukan login): client perlu tahu kapan
			// harus memanggil /auth/refresh vs login ulang.
			if errors.Is(err, helper.ErrExpiredToken) {
				return helper.Fail(c, fiber.StatusUnauthorized, "access token kedaluwarsa")
			}
			return helper.Fail(c, fiber.StatusUnauthorized, "access token tidak valid")
		}

		c.Locals(helper.LocalsAuthUser, authUser)
		return c.Next()
	}
}

// bearerToken mengekstrak token dari header Authorization.
// Format yang diterima: "Bearer <token>" (B/b boleh, whitespace di
// sekitar token boleh).
func bearerToken(c *fiber.Ctx) (string, error) {
	header := c.Get(fiber.HeaderAuthorization)
	if header == "" {
		return "", errors.New("header kosong")
	}
	parts := strings.SplitN(header, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", errors.New("format bukan Bearer")
	}
	token := strings.TrimSpace(parts[1])
	if token == "" {
		return "", errors.New("token kosong")
	}
	return token, nil
}

// LoginRateLimiter membatasi percobaan login per alamat IP.
// 5 request per menit per IP — lebih dari itu, jawab 429 dengan
// header Retry-After. Anti brute-force.
func LoginRateLimiter() fiber.Handler {
	return limiter.New(limiter.Config{
		Max:        5,
		Expiration: 1 * time.Minute,
		KeyGenerator: func(c *fiber.Ctx) string {
			return c.IP()
		},
		LimitReached: func(c *fiber.Ctx) error {
			c.Set("Retry-After", "60")
			return helper.Fail(c, fiber.StatusTooManyRequests,
				"terlalu banyak percobaan login, coba lagi dalam satu menit")
		},
	})
}
