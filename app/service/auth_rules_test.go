// Unit test untuk business rules autentikasi (auth_rules.go).
// Tidak menyalakan server, tidak menyentuh database, tidak membuat
// fiber.Ctx — itulah manfaat memisahkan business rules murni.
package service

import (
	"testing"

	"api-students/app/model"
)

// TestCheckPasswordStrength memeriksa aturan kekuatan password:
// panjang minimal, harus ada huruf dan angka, dan tidak termasuk
// daftar password umum.
func TestCheckPasswordStrength(t *testing.T) {
	tests := []struct {
		name     string
		password string
		want     string
	}{
		{"terlalu pendek", "abc1", "minimal 8 karakter"},
		{"tanpa angka", "abcdefghi", "harus memuat huruf dan angka"},
		{"tanpa huruf", "123456789", "harus memuat huruf dan angka"},
		{"terlalu umum", "password1", "password terlalu umum"},
		{"terlalu umum beda huruf besar", "Password1", "password terlalu umum"},
		{"valid", "rahasia123", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := checkPasswordStrength(tt.password); got != tt.want {
				t.Errorf("checkPasswordStrength(%q) = %q, want %q",
					tt.password, got, tt.want)
			}
		})
	}
}

// TestValidateRegister_Valid: semua field valid tidak menghasilkan error.
func TestValidateRegister_Valid(t *testing.T) {
	errs := ValidateRegister(model.RegisterRequest{
		Username: "sari",
		Email:    "sari@example.com",
		Password: "rahasia123",
	})
	if len(errs) != 0 {
		t.Errorf("seharusnya valid, dapat error: %v", errs)
	}
}

// TestValidateRegister_UsernameInvalid: username dengan karakter
// di luar whitelist harus ditolak.
func TestValidateRegister_UsernameInvalid(t *testing.T) {
	errs := ValidateRegister(model.RegisterRequest{
		Username: "sa ri!",
		Email:    "sari@example.com",
		Password: "rahasia123",
	})
	if _, ok := errs["username"]; !ok {
		t.Error("username dengan spasi dan tanda seru seharusnya ditolak")
	}
}

// TestValidateRegister_EmailInvalid: email tidak berformat ditolak.
func TestValidateRegister_EmailInvalid(t *testing.T) {
	errs := ValidateRegister(model.RegisterRequest{
		Username: "sari",
		Email:    "bukan-email",
		Password: "rahasia123",
	})
	if _, ok := errs["email"]; !ok {
		t.Error("email tidak berformat seharusnya ditolak")
	}
}

// TestValidateLogin_TidakMemeriksaKekuatan: validasi login hanya
// cek kelengkapan; password lemah masih lolos di sini. Aturan
// kekuatan hanya diberlakukan saat register.
func TestValidateLogin_TidakMemeriksaKekuatan(t *testing.T) {
	errs := ValidateLogin(model.LoginRequest{Username: "sari", Password: "a"})
	if len(errs) != 0 {
		t.Errorf("login tidak boleh memeriksa kekuatan password: %v", errs)
	}
}

// TestValidateLogin_Kosong: username dan password kosong keduanya ditolak.
func TestValidateLogin_Kosong(t *testing.T) {
	errs := ValidateLogin(model.LoginRequest{})
	if _, ok := errs["username"]; !ok {
		t.Error("username kosong seharusnya ditolak")
	}
	if _, ok := errs["password"]; !ok {
		t.Error("password kosong seharusnya ditolak")
	}
}

// TestIsValidUsername: karakter di luar whitelist ditolak, yang
// diizinkan lolos. Username kosong bukan urusan fungsi ini —
// ValidateRegister sudah menolaknya lebih dulu lewat cek panjang.
func TestIsValidUsername(t *testing.T) {
	cases := map[string]bool{
		"sari":       true,
		"user_01":    true,
		"nama.titik": true,
		"a b":        false, // spasi
		"hacker!":    false, // tanda seru
		"abc/def":    false, // garis miring
	}
	for username, want := range cases {
		if got := isValidUsername(username); got != want {
			t.Errorf("isValidUsername(%q) = %v, want %v", username, got, want)
		}
	}
}
