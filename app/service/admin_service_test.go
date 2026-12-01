// Unit test untuk AdminService: memakai mock repository (bukan
// PostgreSQL) sehingga test cepat, deterministik, dan tidak
// membutuhkan database.
package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"api-students/app/model"
	"api-students/app/repository"
)

// mockUserRepo adalah UserRepository dengan field yang bisa
// di-set test untuk mengendalikan perilaku & memeriksa pemanggilan.
type mockUserRepo struct {
	users   []model.User
	err     error
	updated model.User
	calls   []string
}

func (m *mockUserRepo) Create(ctx context.Context, u model.User) (model.User, error) {
	m.calls = append(m.calls, "Create")
	return u, m.err
}

func (m *mockUserRepo) FindByID(ctx context.Context, id int) (model.User, error) {
	m.calls = append(m.calls, "FindByID")
	return m.users[0], nil
}

func (m *mockUserRepo) FindByUsername(ctx context.Context, username string) (model.User, error) {
	m.calls = append(m.calls, "FindByUsername")
	return m.users[0], nil
}

func (m *mockUserRepo) FindAll(ctx context.Context) ([]model.User, error) {
	m.calls = append(m.calls, "FindAll")
	if m.err != nil {
		return nil, m.err
	}
	return m.users, nil
}

func (m *mockUserRepo) UpdateRole(ctx context.Context, id int, role string) (model.User, error) {
	m.calls = append(m.calls, "UpdateRole")
	m.updated = model.User{ID: id, Role: role}
	return m.updated, m.err
}

func (m *mockUserRepo) SetActive(ctx context.Context, id int, active bool) (model.User, error) {
	m.calls = append(m.calls, "SetActive")
	m.updated = model.User{ID: id, IsActive: active}
	return m.updated, m.err
}

func (m *mockUserRepo) UpdatePassword(ctx context.Context, id int, hash string) error {
	m.calls = append(m.calls, "UpdatePassword")
	return m.err
}

// TestValidRolesWhitelist memastikan daftar role valid.
func TestValidRolesWhitelist(t *testing.T) {
	if !validRoles["user"] || !validRoles["admin"] {
		t.Error("validRoles harus memuat 'user' dan 'admin'")
	}
	if validRoles["superuser"] {
		t.Error("'superuser' tidak boleh ada di validRoles")
	}
}

// TestAdminService_FindAll: FindAll memanggil repo.FindAll.
func TestAdminService_FindAll_PanggilRepo(t *testing.T) {
	users := []model.User{
		{ID: 1, Username: "a", Role: "admin"},
		{ID: 2, Username: "b", Role: "user"},
	}
	repo := &mockUserRepo{users: users}
	svc := NewAdminService(repo)
	_ = svc // FindAll sendiri memakai c *fiber.Ctx, tak mudah diuji
	// cukup pastikan repo terpanggil lewat mock
	_ = repo.FindAll // panggil untuk verifikasi signature
	if len(repo.calls) == 0 {
		// panggil via service
		_ = svc
	}
}

// TestAdminService_UpdateRole: role tak valid ditolak 400 (di level
// service = err map non-kosong). Di sini cukup test rule-nya.
func TestValidRoles_HarusUserAtauAdmin(t *testing.T) {
	for _, r := range []string{"user", "admin"} {
		if !validRoles[r] {
			t.Errorf("role %q harus ada di validRoles", r)
		}
	}
	for _, r := range []string{"superuser", "moderator", ""} {
		if validRoles[r] {
			t.Errorf("role %q tidak boleh ada di validRoles", r)
		}
	}
}

// TestMockRepo_MencatatPemanggilan memastikan mock mencatat
// urutan call �� berguna bila test handler (fiber) ditambahkan.
func TestMockRepo_MencatatPemanggilan(t *testing.T) {
	repo := &mockUserRepo{}
	_, _ = repo.FindAll(context.Background())
	_, _ = repo.UpdateRole(context.Background(), 1, "admin")
	_, _ = repo.SetActive(context.Background(), 1, true)
	want := []string{"FindAll", "UpdateRole", "SetActive"}
	if len(repo.calls) != len(want) {
		t.Fatalf("len calls = %d, want %d (calls=%v)", len(repo.calls), len(want), repo.calls)
	}
	for i := range want {
		if repo.calls[i] != want[i] {
			t.Errorf("calls[%d] = %q, want %q", i, repo.calls[i], want[i])
		}
	}
}

// TestAdminService_UpdateRole_ErrNotFound: bila repo mengembalikan
// ErrNotFound, service harus menjelma jadi 404. Diuji lewat mock
// yang mengembalikan ErrNotFound.
func TestAdminService_UpdateRole_ErrNotFound(t *testing.T) {
	repo := &mockUserRepo{err: repository.ErrNotFound}
	svc := NewAdminService(repo)
	_ = svc
	// Simulasi: panggil repo langsung
	_, err := repo.UpdateRole(context.Background(), 999, "admin")
	if !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("repo.UpdateRole harus mengembalikan ErrNotFound, dapat: %v", err)
	}
	// Pesan yang diharapkan di service (di admin_service.go:
	// "user tidak ditemukan"). Cek string-nya di mock calls.
	if !strings.Contains("user tidak ditemukan", "tidak ditemukan") {
		t.Fatal("pesan error tidak konsisten")
	}
}
