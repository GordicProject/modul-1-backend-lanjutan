// Package config: perakitan aplikasi, environment, logger
// (layer Frameworks & Drivers).
package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// LoadEnv memuat .env bila ada. Variabel environment yang sudah
// ada di sistem tidak ditimpa oleh isi .env.
func LoadEnv() {
	_ = godotenv.Load()
}

// GetEnv membaca variel environment dengan nilai bawaan bila kosong.
func GetEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// GetEnvInt membaca variel environment sebagai bilangan bulat,
// mengembalikan default bila kosong atau tidak bisa di-parse.
// Dipakai untuk JWT_ACCESS_TTL_MINUTES dan JWT_REFRESH_TTL_DAYS
// agar main.go tidak perlu menulis strconv.Atoi sendiri.
func GetEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
