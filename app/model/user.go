package model

import "time"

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
