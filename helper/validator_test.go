// Unit test untuk aturan validasi di helper/validator.go.
// Tidak menyalakan server, tidak menyentuh database, tidak membuat
// fiber.Ctx.
package helper

import (
	"testing"

	"api-students/app/model"
)

// TestPasswordStrength memeriksa aturan kekuatan password:
// panjang minimal, harus ada huruf dan angka, dan tidak termasuk
// daftar password umum.
//
// Nilai kembalian: string kosong berarti KUAT (lolos), string berisi
// adalah pesan pelanggaran.
//
// Catatan: pada Fase 5 modul 7, fungsi ini dipindah apa adanya dari
// auth_rules.go Modul 5 (dulu bernama checkPasswordStrength). Test
// ini memastikan semantik-nya tetap utuh — password kuat menghasilkan
// string kosong.
//
// (Bug tertanam #7 lampiran C.8 adalah di tag `strongpassword` yang
// memanggil fungsi ini dengan `!= ""`; di sini kita menguji funsinya
// sendiri, bukan cara memanggilnya.)
func TestPasswordStrength(t *testing.T) {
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
			if got := passwordStrength(tt.password); got != tt.want {
				t.Errorf("passwordStrength(%q) = %q, want %q",
					tt.password, got, tt.want)
			}
		})
	}
}

// TestStrongPasswordTag menguji perilaku tag strongpassword pada
// RegisterRequest melalui jalur nyata ValidateStruct (bug tertanam #7:
// `!= ""` membuat password kuat ditolak dan password lemah lolos).
//
// Setelah perbaikan (`== ""`):
//   - password kuat  -> tidak dilaporkan (valid, lolos)
//   - password lemah -> dilaporkan dengan pesan yang sesuai
func TestStrongPasswordTag(t *testing.T) {
	tests := []struct {
		name        string
		password    string
		wantReport  bool
		wantMessage string
	}{
		{"kuat lolos", "rahasia123", false, ""},
		{"terlalu pendek", "ab1", true, "minimal 8 karakter"},
		{"tanpa angka", "abcdefghi", true, "harus memuat huruf dan angka"},
		{"terlalu umum", "password123", true, "password terlalu umum"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := model.RegisterRequest{
				Username: "pengguna01",
				Email:    "p@unair.ac.id",
				Password: tt.password,
			}
			errs := ValidateStruct(req)
			if !tt.wantReport && errs != nil {
				t.Fatalf("password %q seharusnya lolos, malah ditolak: %v",
					tt.password, errs)
			}
			if tt.wantReport {
				if errs == nil {
					t.Fatalf("password %q seharusnya ditolak, malah lolos",
						tt.password)
				}
				if got := errs["password"]; got != tt.wantMessage {
					t.Errorf("pesan password = %q, want %q",
						got, tt.wantMessage)
				}
				if got := errs["password"]; got == "" {
					t.Errorf("pesan validasi tidak boleh string kosong (C.8 #3)")
				}
			}
		})
	}
}
