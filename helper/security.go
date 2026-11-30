package helper

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"golang.org/x/crypto/bcrypt"
)

// bcryptCost: semakin besar, semakin lambat menebak password satu per satu.
// 12 adalah kompromi lazim (tugas mensyaratkan minimal 10).
// 2^12 putaran internal membuat brute-force dengan GPU jauh lebih mahal,
// namun masih dapat diproses dalam hitungan puluhan milidetik saat login.
const bcryptCost = 12

// dummyHash dipakai ketika username tidak ditemukan, agar waktu tanggap
// login mirip dengan kasus password salah (mencegah timing attack /
// user enumeration lewat selisih waktu respons).
//
// CATATAN: dibuat saat package dimuat, dengan cost yang sama dengan
// HashPassword. Hash literal yang salah bentuk akan ditolak bcrypt
// seketika (tanpa putaran internal), sehingga waktu respons user-tidak-
// ada menjadi jauh lebih cepat dan celah timing attack terbuka kembali.
var dummyHash = mustDummyHash()

// mustDummyHash membuat hash bcrypt dari string fiksi, sekali, saat
// package dimuat. String ini tidak pernah dipakai untuk login; hanya
// fungsinya sebagai "pembuang waktu" yang mirip dengan VerifyPassword.
func mustDummyHash() []byte {
	h, err := bcrypt.GenerateFromPassword([]byte("dummy-password-not-used"), bcryptCost)
	if err != nil {
		panic("gagal membuat dummy hash: " + err.Error())
	}
	return h
}

// HashPassword mengubah password menjadi hash yang tidak dapat
// dikembalikan (one-way). Mengembalikan string bcrypt termasuk salt.
func HashPassword(plain string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

// VerifyPassword membandingkan password dengan hash-nya.
// Mengembalikan true hanya bila cocok (tanpa bocorkan apa yang salah).
func VerifyPassword(hash, plain string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)) == nil
}

// VerifyDummyPassword sengaja membuang waktu seperti VerifyPassword.
// Dipanggil saat username tidak ditemukan, agar durasi tanggap serupa
// dengan kasus password salah dan tidak membocorkan keberadaan user.
func VerifyDummyPassword(plain string) {
	_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(plain))
}

// RandomToken: string acak yang aman secara kriptografis.
// math/rand TIDAK BOLEH dipakai — nilainya dapat diprediksi penyerang
// yang mengetahui state RNG. crypto/rand memakai sumber entropi sistem.
// Hasilnya di-encode hex (2 karakter per byte), 32 byte = 64 karakter.
func RandomToken(numBytes int) (string, error) {
	buf := make([]byte, numBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// SHA256Hex menghitung hash SHA-256 lalu encode hex. Dipakai untuk
// menyimpan refresh token dalam bentuk hash — token aslinya tidak
// pernah tersimpan, sehingga bocornya database tidak membuka akses baru.
// (SHA-256 cukup di sini karena tokennya acak 32 byte, bukan buatan
// manusia yang bisa ditebak seperti password.)
func SHA256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
