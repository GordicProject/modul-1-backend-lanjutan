package config

import (
	"log/slog"

	"github.com/gofiber/fiber/v2"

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
	route.Register(app, deps)

	// Penampung terakhir untuk URL yang tidak dikenal.
	app.Use(func(c *fiber.Ctx) error {
		return helper.Fail(c, fiber.StatusNotFound, "endpoint tidak ditemukan")
	})
	return app
}

// newErrorHandler adalah jaring pengaman terakhir: error yang tidak
// tertangani di service berakhir di sini dengan format yang konsisten.
func newErrorHandler(logger *slog.Logger) fiber.ErrorHandler {
	return func(c *fiber.Ctx, err error) error {
		status := fiber.StatusInternalServerError
		message := "terjadi error pada server"
		if e, ok := err.(*fiber.Error); ok {
			status = e.Code
			message = e.Message
		}
		logger.Error("unhandled_error",
			slog.String("path", c.Path()),
			slog.Int("status", status),
			slog.String("error", err.Error()),
		)
		return helper.Fail(c, status, message)
	}
}
