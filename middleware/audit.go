// Package middleware — modul 10.4: Audit Trail & Logging.
// Setiap aksi keamanan (login gagal, token expired, role denied,
// rate limit triggered) dicatat ke file audit log dalam format JSON
// terstruktur, terpisah dari log aplikasi biasa.
//
// File audit: logs/audit.log
// Rotasi: otomatis (lumberjack, max 5 file, max 14 hari).
package middleware

import (
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/gofiber/fiber/v2"
	"gopkg.in/natefinch/lumberjack.v2"

	"api-students/helper"
)

// auditRecord adalah satu baris audit log (JSON).
type auditRecord struct {
	Timestamp  string `json:"timestamp"`
	RequestID  string `json:"request_id,omitempty"`
	EventType  string `json:"event_type"`
	IP         string `json:"ip"`
	Username   string `json:"username,omitempty"`
	UserID     int    `json:"user_id,omitempty"`
	Role       string `json:"role,omitempty"`
	StatusCode int    `json:"status_code"`
	Detail     string `json:"detail,omitempty"`
}

// auditLogger menulis ke file audit.log, terpisah dari log aplikasi.
type auditLogger struct {
	logger *slog.Logger
}

// NewAuditLogger membuat logger audit.
// File: logs/audit.log — hanya untuk event keamanan, bukan request biasa.
func NewAuditLogger() (*auditLogger, error) {
	if err := os.MkdirAll("logs", 0o755); err != nil {
		return nil, err
	}
	rotator := &lumberjack.Logger{
		Filename:   filepath.Join("logs", "audit.log"),
		MaxSize:    10,
		MaxBackups: 5,
		MaxAge:     14,
		Compress:   true,
	}
	handler := slog.NewJSONHandler(rotator, &slog.HandlerOptions{Level: slog.LevelInfo})
	return &auditLogger{logger: slog.New(handler)}, nil
}

// AuditMiddleware dipasang global. Ia tidak memproses request biasa —
// hanya mencatat event yang bersifat keamanan. Deteksi dilakukan
// berdasarkan status code & path pada respons akhir.
func (a *auditLogger) AuditMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()

		// Ambil status code aktual (perhatikan: ErrorHandler sudah
		// berjalan sebelum middleware ini kembali, jadi status di
		// c.Response() sudah benar untuk AppError).
		status := c.Response().StatusCode()

		// Tentukan apakah ini event audit (keamanan) atau request biasa.
		// Yang dicatat:
		//  - 401 (unauthorized / token expired / token invalid)
		//  - 403 (forbidden / role denied)
		//  - 429 (rate limit triggered)
		//  - 413 (payload too large — mungkin DoS attempt)
		//  - 5xx (server error — perlu ditelusuri)
		isAudit := status == fiber.StatusUnauthorized ||
			status == fiber.StatusForbidden ||
			status == fiber.StatusTooManyRequests ||
			status == fiber.StatusRequestEntityTooLarge ||
			status >= fiber.StatusInternalServerError

		if !isAudit {
			return err
		}

		// Susun record.
		rec := auditRecord{
			Timestamp:  start.UTC().Format(time.RFC3339),
			RequestID:  helper.RequestID(c),
			IP:         c.IP(),
			StatusCode: status,
		}

		// Event type berdasarkan status.
		switch {
		case status == fiber.StatusTooManyRequests:
			rec.EventType = "rate_limit_triggered"
		case status == fiber.StatusForbidden:
			// 403 bisa karena role tidak cukup atau akun nonaktif.
			// Detail dari response body (jika AppError).
			if appErr, ok := asAppError(err); ok {
				rec.EventType = "access_denied"
				rec.Detail = appErr.Code
			} else {
				rec.EventType = "access_denied"
			}
		case status == fiber.StatusRequestEntityTooLarge:
			rec.EventType = "payload_too_large"
		case status >= fiber.StatusInternalServerError:
			rec.EventType = "server_error"
		case status == fiber.StatusUnauthorized:
			// 401: bedakan token expired vs invalid vs belum login.
			if appErr, ok := asAppError(err); ok {
				rec.EventType = "unauthorized"
				rec.Detail = appErr.Message
			} else {
				rec.EventType = "unauthorized"
			}
		}

		// Jika user sudah terautentikasi (ada di Locals), sertakan
		// identitasnya agar audit trail bisa dikaitkan ke user.
		if authUser, ok := helper.CurrentUser(c); ok {
			rec.UserID = authUser.UserID
			rec.Username = authUser.Username
			rec.Role = authUser.Role
		}

		// Log ke audit.log sebagai satu baris JSON.
		attrs := []slog.Attr{
			slog.String("request_id", rec.RequestID),
			slog.String("event_type", rec.EventType),
			slog.String("ip", rec.IP),
			slog.String("method", c.Method()),
			slog.String("path", c.Path()),
			slog.Int("status_code", rec.StatusCode),
		}
		if rec.Username != "" {
			attrs = append(attrs,
				slog.String("username", rec.Username),
				slog.Int("user_id", rec.UserID),
				slog.String("role", rec.Role))
		}
		if rec.Detail != "" {
			attrs = append(attrs, slog.String("detail", rec.Detail))
		}
		a.logger.LogAttrs(c.UserContext(), slog.LevelWarn, "audit_event", attrs...)

		return err
	}
}

// asAppError mencoba meng-unwrap error ke *helper.AppError.
func asAppError(err error) (*helper.AppError, bool) {
	if err == nil {
		return nil, false
	}
	var appErr *helper.AppError
	if ok := errors.As(err, &appErr); ok {
		return appErr, true
	}
	return nil, false
}
