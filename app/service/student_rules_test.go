package service

import (
	"testing"

	"api-students/app/model"
)

// Pengujian ini tidak menyalakan server, tidak menyentuh database,
// dan tidak membuat fiber.Ctx — itulah manfaat memisahkan business rules.

func TestValidateCreate(t *testing.T) {
	cases := []struct {
		name string
		req  model.CreateStudentRequest
		want []string // field yang diharapkan muncul di errs
	}{
		{"semua valid", model.CreateStudentRequest{NIM: "001", Name: "Alice", Grade: 90}, nil},
		{"nim kosong", model.CreateStudentRequest{NIM: "  ", Name: "Alice"}, []string{"nim"}},
		{"name kosong", model.CreateStudentRequest{NIM: "001", Name: ""}, []string{"name"}},
		{"grade > 100", model.CreateStudentRequest{NIM: "001", Name: "A", Grade: 150}, []string{"grade"}},
		{"grade < 0", model.CreateStudentRequest{NIM: "001", Name: "A", Grade: -5}, []string{"grade"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			errs := ValidateCreate(tc.req)
			for _, f := range tc.want {
				if _, ok := errs[f]; !ok {
					t.Errorf("field %q seharusnya bermasalah, got errs=%v", f, errs)
				}
			}
			if len(tc.want) == 0 && len(errs) != 0 {
				t.Errorf("seharusnya lolos validasi, got errs=%v", errs)
			}
		})
	}
}

func TestValidateReplace(t *testing.T) {
	errs := ValidateReplace(model.ReplaceStudentRequest{NIM: "", Name: "A", Grade: 50})
	if _, ok := errs["nim"]; !ok {
		t.Error("nim kosong pada PUT seharusnya bermasalah")
	}
}

func TestApplyPatch(t *testing.T) {
	inactive := false
	current := model.Student{ID: 1, NIM: "001", Name: "Alice", Grade: 88, IsActive: true}

	// Ubah hanya isActive.
	got, errs := ApplyPatch(current, model.PatchStudentRequest{IsActive: &inactive})
	if len(errs) != 0 {
		t.Fatalf("tidak seharusnya ada error: %v", errs)
	}
	if got.IsActive {
		t.Error("is_active seharusnya berubah menjadi false")
	}
	if got.Name != "Alice" {
		t.Error("field yang tidak dikirim seharusnya tidak berubah")
	}

	// Grade di luar rentang.
	bad := 120.0
	_, errs = ApplyPatch(current, model.PatchStudentRequest{Grade: &bad})
	if _, ok := errs["grade"]; !ok {
		t.Error("grade 120 seharusnya ditolak")
	}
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
