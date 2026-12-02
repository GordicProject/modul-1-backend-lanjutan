package service

// MaxCreditsPerSemester adalah batas SKS yang boleh diambil dalam satu KRS.
const MaxCreditsPerSemester = 24

// WithinCreditLimit adalah aturan murni (tanpa database/Fiber). TIDAK
// cukup menjamin batas SKS: yang menjamin angka "taken" masih berlaku
// adalah kunci LockStudent, bukan fungsi ini.
func WithinCreditLimit(taken, adding int) bool {
	return taken+adding <= MaxCreditsPerSemester
}

// CreditsAfterSwap menghitung SKS setelah pindah kelas.
func CreditsAfterSwap(taken, leaving, joining int) int {
	return taken - leaving + joining
}
