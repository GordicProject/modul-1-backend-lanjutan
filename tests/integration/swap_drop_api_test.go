//go:build integration

// Tugas mandiri D.2 (modul 12): dua test endpoint swap & drop plus
// bukti mutation untuk masing-masing. Memakai helper bersama (newAPI,
// seedStudent, seedCourse, countRows) dari file tetangga.
package integration_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"api-students/app/model"
)

// do mengirim sebuah request atas nama student dan mengembalikan status
// serta isi body JSON-nya. Body kosong pada respons 204 menghasilkan map
// kosong. Memakai t.Fatalf, jadi hanya boleh dipanggil dari goroutine test.
func (a api) do(t *testing.T, student model.User, method, path, body string) (int, map[string]any) {
	t.Helper()
	token, err := a.jwt.GenerateAccess(model.User{ID: student.ID, Username: student.Username, Role: "user"})
	if err != nil {
		t.Fatalf("membuat token: %v", err)
	}
	var req *http.Request
	if body != "" {
		req = httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
	} else {
		req = httptest.NewRequest(method, path, nil)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := a.app.Test(req, -1)
	if err != nil {
		t.Fatalf("request %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("membaca body: %v", err)
	}
	var m map[string]any
	_ = json.Unmarshal(raw, &m) // 204 tanpa body: tetap map kosong
	return resp.StatusCode, m
}

// eventCount jumlah baris outbox untuk user dan event_type tertentu.
func eventCount(t *testing.T, userID int, eventType string) int {
	t.Helper()
	return countRows(t,
		`SELECT COUNT(*) FROM outbox WHERE (payload->>'user_id')::INT = $1 AND event_type = $2`,
		userID, eventType)
}

// enrolledN jumlah pendaftar sebuah kelas.
func enrolledN(t *testing.T, courseID int) int {
	t.Helper()
	return countRows(t, `SELECT enrolled_count FROM courses WHERE id = $1`, courseID)
}

// hasEnrollment ada/belumnya baris enrollments untuk (kelas, user).
func hasEnrollment(t *testing.T, courseID, userID int) bool {
	t.Helper()
	return countRows(t,
		`SELECT COUNT(*) FROM enrollments WHERE course_id = $1 AND user_id = $2`,
		courseID, userID) > 0
}

// Test 1 — POST /enrollments/swap dengan kelas tujuan penuh:
// mahasiswa tetap di kelas asal, counter tidak berubah, tanpa event.
func TestSwapEndpoint_FullTargetKeepsOriginal(t *testing.T) {
	a := newAPI(t)
	original := seedStudent(t)
	filler := seedStudent(t)
	from := seedCourse(t, 3, 40)
	target := seedCourse(t, 3, 1) // satu kursi, sudah diisi filler

	if status, _ := a.enroll(t, filler, target.ID); status != http.StatusCreated {
		t.Fatalf("isi kursi target: status = %d, seharusnya 201", status)
	}
	if status, _ := a.enroll(t, original, from.ID); status != http.StatusCreated {
		t.Fatalf("daftar di kelas asal: status = %d, seharusnya 201", status)
	}

	status, m := a.do(t, original, http.MethodPost, "/api/v1/enrollments/swap",
		`{"from_course_id":`+strconv.Itoa(from.ID)+`,"to_course_id":`+strconv.Itoa(target.ID)+`}`)
	if status != http.StatusConflict || m["code"] != "COURSE_FULL" {
		t.Fatalf("swap ke kelas penuh: dapat %d %v, seharusnya 409 COURSE_FULL", status, m)
	}

	if !hasEnrollment(t, from.ID, original.ID) {
		t.Error("setelah swap gagal, baris enrollments kelas asal hilang (seharusnya tetap ada)")
	}
	if hasEnrollment(t, target.ID, original.ID) {
		t.Error("mahasiswa tercatat di kelas yang penuh (tidak seharusnya)")
	}
	if n := enrolledN(t, from.ID); n != 1 {
		t.Errorf("enrolled_count kelas asal = %d, seharusnya tetap 1", n)
	}
	if n := enrolledN(t, target.ID); n != 1 {
		t.Errorf("enrolled_count kelas tujuan = %d, seharusnya tetap 1", n)
	}
	if n := eventCount(t, original.ID, model.EventEnrollmentSwapped); n != 0 {
		t.Errorf("event enrollment.swapped = %d, seharusnya 0", n)
	}
}

// Test 2 — DELETE /courses/:id/enroll keluar dengan sukses:
// 204, baris hilang, counter berkurang, tepat satu event drop.
func TestDropEndpoint_RemovesEnrollment(t *testing.T) {
	a := newAPI(t)
	student := seedStudent(t)
	course := seedCourse(t, 3, 40)

	if status, _ := a.enroll(t, student, course.ID); status != http.StatusCreated {
		t.Fatalf("pendaftaran awal: status = %d, seharusnya 201", status)
	}
	if n := enrolledN(t, course.ID); n != 1 {
		t.Fatalf("enrolled_count sebelum drop = %d, seharusnya 1", n)
	}

	status, m := a.do(t, student, http.MethodDelete,
		"/api/v1/courses/"+strconv.Itoa(course.ID)+"/enroll", "")
	if status != http.StatusNoContent {
		t.Fatalf("drop: status = %d, seharusnya 204 (body: %v)", status, m)
	}
	if hasEnrollment(t, course.ID, student.ID) {
		t.Error("baris enrollments masih ada setelah drop")
	}
	if n := enrolledN(t, course.ID); n != 0 {
		t.Errorf("enrolled_count setelah drop = %d, seharusnya 0", n)
	}
	if n := eventCount(t, student.ID, model.EventEnrollmentDropped); n != 1 {
		t.Errorf("event enrollment.dropped = %d, seharusnya tepat 1", n)
	}
}
