// Package middleware: layer pemeriksaan (Frameworks & Drivers).
// Dipasang per grup atau global; tidak berisi business rules.
package middleware

import (
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/helmet"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"

	"api-students/helper"
)

// Register memasang seluruh middleware yang berlaku untuk semua route.
// Urutan penting: middleware dieksekusi sesuai urutan pemasangan.
// allowedOrigins membatasi origin yang boleh memanggil API (dari env
// ALLOWED_ORIGINS, dipisah koma). Kosong -> hanya localhost:5173.
func Register(app *fiber.App, logger *slog.Logger, allowedOrigins string) {
	app.Use(requestid.New())              // 1. beri setiap request satu ID unik
	app.Use(recover.New())                // 2. tangkap panic agar server tidak mati
	app.Use(helmet.New())                 // 3. pasang header keamanan dasar
	app.Use(corsPolicy(allowedOrigins))   // 4. CORS terbatas (bukan * terbuka)
	app.Use(RequestLogger(logger))        // 5. catat setiap request
}

// corsPolicy membatasi origin yang boleh memanggil API.
// CORS yang terlalu longgar (AllowOrigins: "*") membuat situs mana pun
// bisa memanggil API dari browser pemakai; daftar dari environment
// menutup celah itu.
func corsPolicy(allowedOrigins string) fiber.Handler {
	if strings.TrimSpace(allowedOrigins) == "" {
		allowedOrigins = "http://localhost:5173"
	}
	return cors.New(cors.Config{
		AllowOrigins: allowedOrigins,
		AllowMethods: "GET,POST,PUT,PATCH,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	})
}

// RequestLogger mencatat setiap request ke log terstruktur.
// Perhatikan polanya: fungsi yang MENGEMBALIKAN fungsi (closure) —
// inilah cara middleware menerima dependensi dari luar.
func RequestLogger(logger *slog.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next() // serahkan ke middleware/handler berikutnya

		requestID, _ := c.Locals("requestid").(string)

		// Sejak handler mengembalikan error alih-alih menulis response
		// sendiri, status pada c.Response() BELUM terisi ketika baris ini
		// dijalankan: ErrorHandler baru berjalan setelah seluruh rangkaian
		// middleware selesai. Tanpa koreksi di bawah, setiap kegagalan
		// tercatat sebagai 200.
		status := c.Response().StatusCode()
		if err != nil {
			var appErr *helper.AppError
			if errors.As(err, &appErr) {
				status = appErr.Status
			} else {
				status = fiber.StatusInternalServerError
			}
		}

		attrs := []any{
			slog.String("request_id", requestID),
			slog.String("method", c.Method()),
			slog.String("path", c.Path()),
			slog.Int("status", status),
			slog.Duration("duration", time.Since(start)),
			slog.String("ip", c.IP()),
		}
		// Bila request lolos RequireAuth, sertakan identitas pemanggil
		// agar access log dapat dikaitkan dengan user tertentu.
		if authUser, ok := helper.CurrentUser(c); ok {
			attrs = append(attrs,
				slog.Int("user_id", authUser.UserID),
				slog.String("role", authUser.Role))
		}
		logger.Info("http_request", attrs...)
		return err
	}
}

var methodsWithBody = map[string]bool{
	fiber.MethodPost:  true,
	fiber.MethodPut:   true,
	fiber.MethodPatch: true,
}

// RequireJSON menolak request berisi body yang Content-Type-nya bukan JSON.
// Dipasang per grup route, bukan global.
func RequireJSON(c *fiber.Ctx) error {
	if methodsWithBody[c.Method()] {
		ct := c.Get("Content-Type")
		if !strings.HasPrefix(ct, fiber.MIMEApplicationJSON) {
			return helper.UnsupportedMediaType(
				"Content-Type harus application/json")
		}
	}
	return c.Next()
}
