// Package config: perakitan aplikasi, environment, logger
// (layer Frameworks & Drivers).
package config

import (
	"os"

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
