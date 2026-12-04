package service_test

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	"api-students/app/model"
	"api-students/app/repository"
	"api-students/app/service"
	"api-students/config"
	"api-students/helper"
	"api-students/route"
)

// Test di file ini memakai package service_test (black-box): ia hanya dapat
// memakai apa yang di-export oleh package service, persis seperti kode lain
// di luar package. Yang diuji adalah perilaku yang terlihat dari luar —
// status code dan isi response — bukan detail di dalam service.

const (
	courseA     = 1 // longgar
	courseB     = 2 // penuh
	studentA    = 7
	studentB    = 8
)

// sharedCourses menampung state kelas selama test berjalan.
var sharedCourses = newFakeCourseRepo(
	[]model.Course{
		{ID: courseA, Code: "IF101", Name: "Pemrograman Backend Lanjut", Credits: 3, Quota: 40},
		{ID: courseB, Code: "IF102", Name: "Basis Data Lanjut", Credits: 3, Quota: 1, EnrolledCount: 1},
	},
	map[[2]int]bool{{courseB, studentA}: true},
	map[int]int{},
	map[int]int{},
)

type testEnv struct {
	app *fiber.App
	jwt *helper.JWTManager
}

// newTestEnv menyusun aplikasi lengkap — middleware, route, dan error
// handler yang SAMA dengan production — tetapi repository-nya diganti fake.
// Setiap test memanggil fungsi ini sendiri sehingga mendapat fake yang baru.
func newTestEnv(t *testing.T) testEnv {
	t.Helper()
	courses := sharedCourses
	courseService := service.NewCourseService(
		courses,
		newFakeOutbox(),
		&repository.TxManager{},
	)
	jwtManager := helper.NewJWTManager("secret-khusus-test-minimal-32-karakter", "test", 0)
	app := config.NewApp(slog.New(slog.NewTextHandler(io.Discard, nil)), route.Dependencies{
		Pool:          nil,
		JWT:           jwtManager,
		CourseService: courseService,
	})
	return testEnv{app: app, jwt: jwtManager}
}

// do mengirim request ke aplikasi TANPA membuka port jaringan. app.Test
// menjalankan seluruh rantai middleware dan handler secara langsung.
func (e testEnv) do(t *testing.T, userID int, method, path, body string) (int, map[string]any) {
	t.Helper()
	token, err := e.jwt.GenerateAccess(model.User{ID: userID, Username: "mhs" + strconv.Itoa(userID), Role: "user"})
	if err != nil {
		t.Fatalf("membuat token: %v", err)
	}
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.app.Test(req, -1) // -1: tanpa batas waktu
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	var parsed map[string]any
	if resp.StatusCode == http.StatusNoContent {
		return resp.StatusCode, map[string]any{}
	}
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		t.Fatalf("%s %s: response bukan JSON: %v", method, path, err)
	}
	return resp.StatusCode, parsed
}

func TestEnroll_Success(t *testing.T) {
	env := newTestEnv(t)
	status, body := env.do(t, studentB, http.MethodPost, "/api/v1/courses/"+strconv.Itoa(courseA)+"/enroll", "")
	if status != http.StatusCreated {
		t.Fatalf("status = %d, seharusnya 201 (body: %v)", status, body)
	}
}

func TestEnroll_CourseFull(t *testing.T) {
	env := newTestEnv(t)
	status, body := env.do(t, studentB, http.MethodPost, "/api/v1/courses/"+strconv.Itoa(courseB)+"/enroll", "")
	if status != http.StatusConflict || body["code"] != "COURSE_FULL" {
		t.Errorf("dapat %d %v, seharusnya 409 COURSE_FULL", status, body["code"])
	}
}

func TestDrop_Success(t *testing.T) {
	env := newTestEnv(t)
	status, _ := env.do(t, studentA, http.MethodDelete, "/api/v1/courses/"+strconv.Itoa(courseB)+"/enroll", "")
	if status != http.StatusNoContent {
		t.Errorf("status = %d, seharusnya 204", status)
	}
}
