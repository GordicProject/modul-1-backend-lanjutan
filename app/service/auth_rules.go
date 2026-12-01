// File ini berisi business rules MURNI autentikasi: tidak menyentuh
// fiber.Ctx, tidak menyentuh database, dan tidak tahu apa pun tentang
// HTTP. Dapat diuji hanya dengan memanggilnya langsung.
package service

import (
	"net/mail"
	"strings"
	"unicode"

	"api-students/app/model"
)

// minPasswordLength adalah panjang minimal password saat register.
const minPasswordLength = 8

// ValidateRegister memeriksa isi POST /auth/register.
// Mengembalikan peta field yang bermasalah; kosong berarti lolos.
func ValidateRegister(req model.RegisterRequest) map[string]string {
	errs := map[string]string{}

	username := strings.TrimSpace(req.Username)
	switch {
	case username == "":
		errs["username"] = "wajib diisi"
	case len(username) < 3:
		errs["username"] = "minimal 3 karakter"
	case !isValidUsername(username):
		errs["username"] = "hanya boleh huruf, angka, titik, dan garis bawah"
	}

	if !isValidEmail(req.Email) {
		errs["email"] = "format email tidak valid"
	}
	if msg := checkPasswordStrength(req.Password); msg != "" {
		errs["password"] = msg
	}
	return errs
}

// ValidateLogin hanya memeriksa kelengkapan (ada atau kosong), BUKAN
// kekuatan password. Password lemah tetap bisa dipakai login — aturan
// kekuatan hanya diberlakukan saat register.
func ValidateLogin(req model.LoginRequest) map[string]string {
	errs := map[string]string{}
	if strings.TrimSpace(req.Username) == "" {
		errs["username"] = "wajib diisi"
	}
	if req.Password == "" {
		errs["password"] = "wajib diisi"
	}
	return errs
}

// checkPasswordStrength: panjang minimal + harus ada huruf dan angka
// + tidak termasuk daftar password yang terlalu umum.
// (Daftar sengaja pendek; sistem nyata memakai database password bocor
// seperti HaveIBeenPwned.)
func checkPasswordStrength(password string) string {
	if len(password) < minPasswordLength {
		return "minimal 8 karakter"
	}
	var hasLetter, hasDigit bool
	for _, r := range password {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return "harus memuat huruf dan angka"
	}
	weak := map[string]bool{
		"password1":   true,
		"12345678":    true,
		"qwerty123":   true,
		"admin123":    true,
		"password123": true,
	}
	if weak[strings.ToLower(password)] {
		return "password terlalu umum"
	}
	return ""
}

// isValidUsername hanya mengizinkan huruf, angka, titik, dan garis
// bawah. Ini membatasi karakter yang bisa masuk ke kolom username.
func isValidUsername(username string) bool {
	for _, r := range username {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '.' && r != '_' {
			return false
		}
	}
	return true
}

// isValidEmail memakai net/mail.ParseAddress yang memeriksa format
// RFC-5322 sederhana (local@domain, domain tak kosong).
func isValidEmail(email string) bool {
	_, err := mail.ParseAddress(email)
	return err == nil
}

// ValidateChangePassword memeriksa aturan untuk mengganti password.
// OldPassword wajib (harus cocok dengan hash di DB — dicek pemanggil
// lewat helper.VerifyPassword); NewPassword wajib dan harus lolos
// aturan kekuatan yang sama dengan register.
func ValidateChangePassword(req model.ChangePasswordRequest) map[string]string {
	errs := map[string]string{}
	if req.OldPassword == "" {
		errs["old_password"] = "wajib diisi"
	}
	if msg := checkPasswordStrength(req.NewPassword); msg != "" {
		errs["new_password"] = msg
	}
	return errs
}
