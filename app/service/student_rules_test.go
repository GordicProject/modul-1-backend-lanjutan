package service

import (
	"testing"

	"api-students/app/model"
	"api-students/helper"
)

// Pengujian ini tidak menyalakan server, tidak menyentuh database,
// dan tidak membuat fiber.Ctx — itulah manfaat memisahkan business
// rules.
//
// Catatan modul 7 (Fase 6): aturan per-field (ValidateCreate,
// ValidateReplace) telah dipindah ke tag pada model dan dieksekusi
// oleh helper.ValidateStruct — diuji langsung lewat helper, bukan
// lewat fungsi per-field yang sudah dihapus.
//
// Yang masih bisa diuji di sini: ApplyPatch (yang kini hanya
// menggabungkan), IsEmptyPatch, dan CountTotalPages.

// TestValidateCreateViaHelper memastikan aturan per-field (yang
// dulu diuji lewat ValidateCreate) tetap berlaku melalui
// helper.ValidateStruct (tag pada model.CreateStudentRequest).
func TestValidateCreateViaHelper(t *testing.T) {
	cases := []struct {
		name string
		req  model.CreateStudentRequest
		want []string // field yang diharapkan bermasalah
	}{
		{"semua valid", model.CreateStudentRequest{NIM: "120201001234", Name: "Alice", Grade: 90}, nil},
		{"nim kosong", model.CreateStudentRequest{NIM: "  ", Name: "Alice"}, []string{"nim"}},
		{"name kosong", model.CreateStudentRequest{NIM: "120201001234", Name: ""}, []string{"name"}},
		{"grade > 100", model.CreateStudentRequest{NIM: "120201001234", Name: "A", Grade: 150}, []string{"grade"}},
		{"grade < 0", model.CreateStudentRequest{NIM: "120201001234", Name: "A", Grade: -5}, []string{"grade"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := helper.ValidateStruct(tc.req)
			for _, f := range tc.want {
				if _, ok := errs[f]; !ok {
					t.Errorf("field %q seharusnya bermasalah, got errs=%v", f, errs)
				}
			}
			if len(tc.want) == 0 && errs != nil {
				t.Errorf("seharusnya lolos validasi, got errs=%v", errs)
			}
		})
	}
}

// TestValidateReplaceViaHelper memastikan aturan per-field (yang
// dulu diuji lewat ValidateReplace) tetap berlaku melalui
// helper.ValidateStruct (tag pada model.ReplaceStudentRequest).
func TestValidateReplaceViaHelper(t *testing.T) {
	errs := helper.ValidateStruct(model.ReplaceStudentRequest{NIM: "", Name: "A", Grade: 50})
	if _, ok := errs["nim"]; !ok {
		t.Errorf("nim kosong pada PUT seharusnya bermasalah; got errs=%v", errs)
	}
}

// TestApplyPatchRemoved: sejak modul 7 (Fase 6), ApplyPatch dihapus
// karena:
//  1. Validasi per-field sudah dikerjakan tag validator
//     (helper.ValidateStruct).
//  2. Penggabungan field ke data lama sudah dikerjakan
//     repository.UpdatePartial (satu UPDATE ... SET).
//
// Jadi tidak ada fungsi ApplyPatch lagi di student_rules.go.
// Test lama tidak relevan; tinggalkan fungsi kosong sebagai
// penanda bahwa fungsi itu sudah dihapus.
func TestApplyPatchRemoved(t *testing.T) {
	_ = model.PatchStudentRequest{}
}

func TestIsEmptyPatch(t *testing.T) {
	if !IsEmptyPatch(model.PatchStudentRequest{}) {
		t.Error("patch kosong seharusnya bernilai true")
	}
	g := 5.0
	if IsEmptyPatch(model.PatchStudentRequest{Grade: &g}) {
		t.Error("patch dengan grade seharusnya bernilai false")
	}
}

func TestCountTotalPages(t *testing.T) {
	cases := []struct{ total, limit, want int }{
		{0, 10, 0},
		{1, 10, 1},
		{10, 10, 1},
		{11, 10, 2},
		{137, 20, 7},
		{5, 0, 0},
	}
	for _, tc := range cases {
		if got := CountTotalPages(tc.total, tc.limit); got != tc.want {
			t.Errorf("total=%d limit=%d: harap %d, dapat %d", tc.total, tc.limit, tc.want, got)
		}
	}
}
