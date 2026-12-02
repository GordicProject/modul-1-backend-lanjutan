// Unit test untuk business rules autentikasi (auth_rules.go).
//
// Catatan modul 7 (Fase 6): aturan per-field (ValidateRegister,
// ValidateLogin, ValidateChangePassword, checkPasswordStrength) telah
// dipindah — aturan per-field menjadi tag pada struct model dan
// dieksekusi oleh helper.ValidateStruct; aturan kekuatan password
// menjadi helper.passwordStrength di helper/validator.go. File
// auth_rules.go sengaja dikosongkan; file test ini menyusul
// dikosongkan. Test terkait sekarang ada di
// helper_test.go (untuk helper.passwordStrength) dan di
// student_rules_test.go / auth_service_test.go (untuk tag).
package service

// Tidak ada fungsi bisnis murni lagi di auth_rules.go yang bisa diuji
// tanpa fiber.Ctx atau helper — semuanya sudah berpindah ke tag.
// Bila aturan lintas-field kembali ditambahkan ke auth_rules.go di
// masa depan, test-nya ditulis di sini.
