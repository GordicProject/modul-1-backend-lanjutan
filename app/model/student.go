// Package model adalah layer paling dalam (Entities): struct entitas
// dan bentuk request-response. Layer ini TIDAK mengimpor apa pun dari
// proyek ini — ia berdiri sendiri dan dapat dikompilasi tanpa kode lain.
package model

import "time"

// Student adalah entitas inti. Aturan-nya (grade 0..100, NIM unik)
// tetap benar tanpa memandang aplikasi web, desktop, atau CLI.
type Student struct {
	ID        int       `json:"id"`
	NIM       string    `json:"nim"`
	Name      string    `json:"name"`
	Grade     float64   `json:"grade"`
	IsActive  bool      `json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
}

// CreateStudentRequest adalah bentuk masukan untuk POST.
// NIM dan Name wajib; Grade & IsActive opsional (nilai bawaan di DB).
//
// Mulai pertemuan modul 7, aturan validasi ditulis sebagai tag pada
// struct: aturan dan bentuk data berada pada baris yang sama, sehingga
// menambah satu field tanpa aturannya menjadi kelalaian yang langsung
// terlihat oleh compiler (field tanpa tag diabaikan oleh validator).
type CreateStudentRequest struct {
	NIM      string  `json:"nim" validate:"required,nospace,nimformat,max=16"`
	Name     string  `json:"name" validate:"required,nospace,min=3,max=100"`
	Grade    float64 `json:"grade" validate:"min=0,max=100"`
	IsActive *bool   `json:"isActive"`
}

// ReplaceStudentRequest adalah bentuk masukan untuk PUT (ganti penuh).
type ReplaceStudentRequest struct {
	NIM      string  `json:"nim" validate:"required,nospace,nimformat,max=16"`
	Name     string  `json:"name" validate:"required,nospace,min=3,max=100"`
	Grade    float64 `json:"grade" validate:"min=0,max=100"`
	IsActive bool    `json:"isActive"`
}

// PatchStudentRequest adalah bentuk masukan untuk PATCH (sebagian).
// Pointer + omitempty: field yang tidak dikirim bernilai nil, jadi
// tidak ikut diubah. omitnil dipilih karena ia menyatakan maksud yang
// sebenarnya: lewati aturan tag berikutnya hanya bila nil.
type PatchStudentRequest struct {
	NIM      *string  `json:"nim,omitempty" validate:"omitnil,nospace,nimformat,max=16"`
	Name     *string  `json:"name,omitempty" validate:"omitnil,nospace,min=3,max=100"`
	Grade    *float64 `json:"grade,omitempty" validate:"omitnil,min=0,max=100"`
	IsActive *bool    `json:"isActive,omitempty"`
}

// ListQuery adalah parameter list dari query string, dengan nilai bawaan
// yang sudah dinormalisasi oleh helper.ParseListQuery.
type ListQuery struct {
	Page     int
	Limit    int
	Search   string
	Sort     string
	Order    string
	IsActive *bool
	MinGrade *float64
	MaxGrade *float64
}

// Offset menghitung offset LIMIT/OFFSET dari nomor halaman.
func (q ListQuery) Offset() int {
	return (q.Page - 1) * q.Limit
}

// Meta adalah metadata paginasi di dalam amplop respons.
type Meta struct {
	Page       int `json:"page"`
	Limit      int `json:"limit"`
	Total      int `json:"total"`
	TotalPages int `json:"totalPages"`
}

// WebResponse adalah amplop seragam untuk semua keluaran.
type WebResponse struct {
	Success bool                   `json:"success"`
	Message string                 `json:"message,omitempty"`
	Data    any                    `json:"data,omitempty"`
	Meta    *Meta                  `json:"meta,omitempty"`
	Errors  map[string]string      `json:"errors,omitempty"`
}

// ValidationError memuat rincian per-field saat validasi gagal (422).
type ValidationError struct {
	Message string              `json:"message"`
	Fields map[string]string   `json:"fields"`
}
