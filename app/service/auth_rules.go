// Package service: file ini DIKOSONGKAN secara sengaja pada Fase 6
// modul 7.
//
// Sebelumnya file ini berisi aturan bisnis autentikasi yang ditulis
// sebagai fungsi per-field (ValidateRegister, ValidateLogin,
// checkPasswordStrength, isValidUsername, isValidEmail,
// ValidateChangePassword).
//
// Mulai Fase 5–6 modul 7, semua aturan tersebut dinyatakan sebagai
// tag pada struct model (lihat app/model/auth.go) dan dieksekusi oleh
// helper.ValidateStruct. passwordStrength (dulu checkPasswordStrength)
// dipindah apa adanya ke helper/validator.go sebagai satu-satunya
// sumber aturan kekuatan password.
//
// Aturan lintas-field yang tidak dapat dinyatakan sebagai tag
// (mis. "setidaknya satu dari N field") akan kembali hidup di file
// ini — bila dibutuhkan.
package service
