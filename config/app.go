package config

import (
	"errors"
	"log/slog"

	"github.com/gofiber/fiber/v2"

	"api-students/app/model"
	"api-students/helper"
	"api-students/middleware"
	"api-students/route"
)

// Dependencies adalah seluruh dependensi yang dibutuhkan route.Register.
// Dipusatkan di struct agar route.go tidak menerima 7 argumen terpisah
// (memori: setiap kali menambah service, hanya struct ini yang berubah).
// Dipakai oleh route.Register dan main.go; di-define di package route
// agar tidak ada import cycle.
type Dependencies = route.Dependencies

// NewApp merakit aplikasi: membuat instance Fiber, memasang middleware,
// lalu mendaftarkan route. File ini adalah tempat seluruh bagian bertemu.
func NewApp(logger *slog.Logger, deps Dependencies) *fiber.App {
	app := fiber.New(fiber.Config{
		AppName: GetEnv("APP_NAME", "Praktikum Backend Lanjut"),
		// Batasi ukuran body agar satu request besar tidak menghabiskan
		// memori server (mis. upload file raksasa yang disamarkan).
		BodyLimit: 1 * 1024 * 1024, // 1 MB
		// ErrorHandler adalah jaring pengaman terakhir: error yang tak
		// tertangani di service berakhir di sini dengan format konsisten.
		ErrorHandler: newErrorHandler(logger),
	})

	allowedOrigins := GetEnv("ALLOWED_ORIGINS", "")
	middleware.Register(app, logger, allowedOrigins)

	// Modul 10.3: Middleware Security — buang header tidak terpercaya,
	// cek ukuran body, bersihkan parameter duplikat di query string.
	app.Use(middleware.SecurityMiddleware())

	// Modul 10.4: Audit Trail — catat event keamanan ke logs/audit.log.
	if auditLogger, err := middleware.NewAuditLogger(); err == nil {
		app.Use(auditLogger.AuditMiddleware())
	} else {
		logger.Warn("gagal membuat audit logger, event keamanan tidak akan dicatat",
			slog.String("error", err.Error()))
	}

	route.Register(app, deps)

	// Penampung terakhir untuk URL yang tidak dikenal — lewat jalur yang
	// sama dengan kegagalan lain (ErrorHandler), bukan menulis response
	// sendiri.
	app.Use(func(c *fiber.Ctx) error {
		return helper.NotFound("endpoint tidak ditemukan")
	})
	return app
}

// newErrorHandler adalah SATU-SATUNYA tempat error berubah menjadi
// response HTTP di seluruh aplikasi.
func newErrorHandler(logger *slog.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		requestID := helper.RequestID(c)

		var appErr *helper.AppError
		switch {
		case errors.As(err, &appErr):
			// Kegagalan yang sudah kita rencanakan.
		case errors.Is(err, fiber.ErrRequestEntityTooLarge):
			appErr = &helper.AppError{
				Status:  fiber.StatusRequestEntityTooLarge,
				Code:    "PAYLOAD_TOO_LARGE",
				Message: "ukuran body melebihi batas yang diizinkan",
			}
		default:
			// Kegagalan yang tidak kita duga.
			var fiberErr *fiber.Error
			if errors.As(err, &fiberErr) {
				appErr = &helper.AppError{
					Status: fiberErr.Code, Code: "HTTP_ERROR",
					Message: fiberErr.Message,
				}
			} else {
				appErr = helper.Internal(err)
			}
		}

		// Hanya kegagalan sisi server (5xx) yang dicatat sebagai Error.
		// Kegagalan 4xx adalah kesalahan pemakai API, bukan kerusakan
		// sistem; mencatatnya sebagai Error membuat log penuh bising
		// sehingga kerusakan yang sesungguhnya justru tenggelam.
		if appErr.Status >= fiber.StatusInternalServerError {
			// appErr.Error() memuat code, message, dan cause (detail
			// teknis) — detail hanya muncul di log, tidak di response.
			logger.Error("request_failed",
				slog.String("request_id", requestID),
				slog.String("path", c.Path()),
				slog.String("code", appErr.Code),
				slog.Int("status", appErr.Status),
				slog.String("error", appErr.Error()))
		} else {
			logger.Warn("request_rejected",
				slog.String("request_id", requestID),
				slog.String("path", c.Path()),
				slog.String("code", appErr.Code),
				slog.Int("status", appErr.Status))
		}

		return c.Status(appErr.Status).JSON(model.ErrorResponse{
			Success:   false,
			Code:      appErr.Code,
			Message:   appErr.Message,
			Fields:    appErr.Fields,
			RequestID: requestID,
		})
	}
}
