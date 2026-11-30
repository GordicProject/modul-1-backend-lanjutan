package model

import "time"

// RefreshToken adalah satu baris pada table refresh_tokens.
// Yang disimpan adalah TokenHash (SHA-256 dari token acak), BUKAN token
// aslinya — bila database bocor, penyerang tidak bisa memakai hash untuk
// membuat akses baru.
//
// RevokedAt nil berarti masih aktif. Rotasi: setiap refresh dipakai,
// token lama langsung dicabut (revoked_at diisi), token baru diterbitkan.
type RefreshToken struct {
	ID        int64
	UserID    int
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}
