// Package middleware — modul 10.3: Middleware Security.
// Layer pemeriksaan tambahan yang melindungi aplikasi dari serangan
// umum: parameter pollution, request terlalu besar, dan header manipulasi.
package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"api-students/helper"
)

// MaxBodySize bytes — batasan keras untuk ukuran body request.
// Fiber config BodyLimit sudah membatasi di level handler; di sini
// kita tambahkan lapisan kedua yang lebih longgar untuk endpoint yang
// memang butuh body besar.
const MaxBodySize = 10 * 1024 * 1024 // 10 MB

// MaxHeaderBytes batasan total ukuran header mentah. Header yang
// sangat besar (mis. ribuan cookie kecil) bisa menghabiskan memori.
const MaxHeaderBytes = 32 * 1024 // 32 KB

// SecurityMiddleware memasang pemeriksaan keamanan tambahan.
// Dipasang global setelah helmet & recover, sebelum route.
//
// Urutan:
//  1. Buang header tidak terpercaya dari client (X-Forwarded-*, X-Real-Ip)
//  2. Cek ukuran body (Content-Length vs MaxBodySize)
//  3. Buang parameter duplikat di query string (anti parameter pollution)
func SecurityMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 1. Buang header yang hanya boleh diisi proxy/reverse proxy.
		// Jika client mengirim langsung, nilainya tidak dapat dipercaya
		// dan bisa dipakai untuk spoofing IP atau request ID.
		stripUntrustedHeaders(c)

		// 2. Cek ukuran body lewat Content-Length.
		cl := c.Request().Header.ContentLength()
		if cl > MaxBodySize {
			return helper.NewRequestTooLarge("ukuran body melebihi batas maksimal")
		}

		// 3. Buang parameter duplikat di query string.
		// Contoh: ?id=1&id=2 — penyerang mencoba membuat server
		// memproses dua nilai sekaligus. Hanya nilai pertama dipertahankan.
		cleanupQueryParams(c)

		return c.Next()
	}
}

// stripUntrustedHeaders membuang header yang tidak boleh dikirim
// oleh client langsung. Header ini biasanya diisi oleh proxy (Nginx,
// Cloudflare, ALB) untuk meneruskan info IP asli.
var untrustedHeaders = []string{
	"X-Forwarded-For",
	"X-Forwarded-Host",
	"X-Forwarded-Proto",
	"X-Real-Ip",
	"X-Remote-Ip",
	"X-Client-Ip",
	"X-Request-Id",
}

func stripUntrustedHeaders(c *fiber.Ctx) {
	for _, h := range untrustedHeaders {
		c.Request().Header.Del(h)
	}
}

// cleanupQueryParams menghapus parameter duplikat di query string.
// Jika "id=1&id=2", hanya "id=1" yang dipertahankan.
func cleanupQueryParams(c *fiber.Ctx) {
	raw := string(c.Request().URI().QueryString())
	if len(raw) == 0 {
		return
	}

	seen := map[string]bool{}
	kept := make([]string, 0, 4)
	params := strings.Split(raw, "&")

	for _, p := range params {
		name := p
		if idx := strings.IndexByte(p, '='); idx >= 0 {
			name = p[:idx]
		}
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if seen[name] {
			continue
		}
		seen[name] = true
		kept = append(kept, p)
	}

	if len(kept) < len(params) {
		c.Request().URI().SetQueryString(strings.Join(kept, "&"))
	}
}
