// Package helper: presenter (menyusun respons keluar) & pembaca
// permintaan masuk. Helper TIDAK bergantung pada repository/service —
// ia hanya menerjemahkan bentuk data.
package helper

import (
	"github.com/gofiber/fiber/v2"

	"api-students/app/model"
)

// Success mengirim 200 (atau status tertentu) dengan amplop seragam.
func Success(c *fiber.Ctx, status int, message string, data any) error {
	return c.Status(status).JSON(model.WebResponse{
		Success: true, Message: message, Data: data,
	})
}

// SuccessList mengirim daftar beserta metadata paginasi.
func SuccessList(c *fiber.Ctx, message string, data any, meta *model.Meta) error {
	return c.Status(fiber.StatusOK).JSON(model.WebResponse{
		Success: true, Message: message, Data: data, Meta: meta,
	})
}

// SuccessCursor mengirim daftar beserta metadata paginasi berbasis
// cursor (next_cursor + has_more, tanpa total halaman). Meta memakai
// CursorMeta, bukan Meta offset-based, karena bentuknya berbeda.
func SuccessCursor(c *fiber.Ctx, message string, data any, meta *model.CursorMeta) error {
	return c.Status(fiber.StatusOK).JSON(struct {
		Success bool            `json:"success"`
		Message string          `json:"message,omitempty"`
		Data    any             `json:"data,omitempty"`
		Meta    *model.CursorMeta `json:"meta,omitempty"`
	}{Success: true, Message: message, Data: data, Meta: meta})
}

// Created mengirim 201 sekaligus memasang header Location.
func Created(c *fiber.Ctx, message string, data any, location string) error {
	c.Set("Location", location)
	return c.Status(fiber.StatusCreated).JSON(model.WebResponse{
		Success: true, Message: message, Data: data,
	})
}

// NoContent mengirim 204 tanpa body (untuk DELETE).
func NoContent(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

// Kegagalan tidak ditangani di sini. Handler membuat *AppError
// (lihat errors.go) lalu mengembalikannya; ErrorHandler terpusat di
// config/app.go yang menuliskan respons. Selama helper penulisan
// respons error masih tersedia di package ini, selalu ada godaan
// memakainya dan merusak keseragaman — compiler menegakkan aturan
// dengan cara helper-nya memang tak ada.
