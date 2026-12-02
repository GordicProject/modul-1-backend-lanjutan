package model

import "time"

// Cursor adalah penanda posisi pada keyset pagination.
type Cursor struct {
	CreatedAt time.Time
	ID        int
}

// CursorQuery merangkum parameter query untuk pagination berbasis
// cursor.
type CursorQuery struct {
	Search   string
	IsActive *bool
	After    *Cursor
	Limit    int
}

// CursorMeta adalah metadata paginasi untuk endpoint berbasis cursor.
// Tidak memuat Total/TotalPages: keduanya tak dapat disediakan tanpa
// COUNT(*) atas seluruh tabel — persis biaya yang dihindari pagination
// berbasis cursor.
type CursorMeta struct {
	Limit      int    `json:"limit"`
	NextCursor string `json:"next_cursor,omitempty"`
	HasMore    bool   `json:"has_more"`
}

// ErrorResponse adalah bentuk kegagalan yang seragam, dikirim oleh
// ErrorHandler terpusat. code dan request_id ditargetkan mesin;
// message dan fields ditargetkan manusia.
type ErrorResponse struct {
	Success   bool              `json:"success"`
	Code      string            `json:"code"`
	Message   string            `json:"message"`
	Fields    map[string]string `json:"fields,omitempty"`
	RequestID string            `json:"request_id,omitempty"`
}

// User adalah entitas pemakai aplikasi. Password disimpan dalam bentuk
// hash bcrypt dan TIDAK PERNAH keluar sebagai JSON (tag json:"-").
// Role disiapkan sekarang (dipakai pada modul authorization berikutnya);
// register selalu menyimpan "user" — tidak pernah diambil dari request
// (cegah mass assignment).
type User struct {
	ID        int       `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Password  string    `json:"-"`
	Role      string    `json:"role"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
}
