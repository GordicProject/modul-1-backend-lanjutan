// File ini berisi business rules MURNI: tidak menyentuh fiber.Ctx,
// tidak menyentuh database, dan tidak tahu apa pun tentang HTTP.
// Dapat diuji hanya dengan memanggilnya langsung.
//
// Catatan modul 7 (Fase 6): aturan per-field (ValidateCreate,
// ValidateReplace) telah dipindah ke tag pada model dan dieksekusi
// oleh helper.ValidateStruct — sehingga dihapus dari file ini.
//
// Yang tetap di sini hanya aturan yang TIDAK dapat dinyatakan
// sebagai tag:
//   - IsEmptyPatch memeriksa HUBUNGAN antar-field (setidaknya satu
//     field harus dikirim). Tag bekerja per-field, jadi tak bisa
//     menulis "setidaknya satu dari N".
//   - CountTotalPages adalah aturan matematis, bukan validasi bentuk.
//
// (Modul 7 runbook menyebut "ApplyPatch" sebagai aturan yang tetap
// di user_rules.go — di proyek ini analogi terdekatnya adalah
// repository.UpdatePartial, yang menggabungkan field pointer non-nil
// dalam satu UPDATE ... SET tanpa SELECT tambahan, jadi tidak perlu
// rakit entity di service. Lihat student_service.go.)
package service

import (
	"api-students/app/model"
)

// IsEmptyPatch menandai permintaan PATCH yang tidak mengubah apa pun.
//
// Aturan ini tidak dapat ditulis sebagai tag: tag memeriksa satu
// field pada satu waktu, sedangkan aturan ini berbicara tentang
// HUBUNGAN antar field — setidaknya satu di antara mereka harus ada.
// Tanpa IsEmptyPatch, PATCH tanpa isi akan melewati repository dan
// mengembalikan data yang sama (waste), padahal seharusnya 400.
func IsEmptyPatch(req model.PatchStudentRequest) bool {
	return req.NIM == nil && req.Name == nil && req.Grade == nil && req.IsActive == nil
}

// CountTotalPages membulatkan ke atas tanpa memakai bilangan pecahan.
// (Aturan matematis, bukan validasi — tetap ada di file ini meski
// modul 7 memindahkan validasi bentuk ke tag.)
func CountTotalPages(total, limit int) int {
	if limit <= 0 {
		return 0
	}
	return (total + limit - 1) / limit
}
