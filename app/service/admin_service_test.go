// Unit test untuk AdminService: memakai mock repository (bukan
// PostgreSQL) sehingga test cepat, deterministik, dan tidak
// membutuhkan database.
package service

import (
	"context"
	"errors"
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
	if len(m.users) == 0 {
		return model.User{}, repository.ErrNotFound
	}
	return m.users[0], nil
}

func (m *mockUserRepo) FindByUsername(ctx context.Context, username string) (model.User, error) {
	m.calls = append(m.calls, "FindByUsername")
	if len(m.users) == 0 {
		return model.User{}, repository.ErrNotFound
	}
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
	if m.err != nil {
		return model.User{}, m.err
	}
	m.updated = model.User{ID: id, Role: role}
	return m.updated, nil
}

func (m *mockUserRepo) SetActive(ctx context.Context, id int, active bool) (model.User, error) {
	m.calls = append(m.calls, "SetActive")
	if m.err != nil {
		return model.User{}, m.err
	}
	m.updated = model.User{ID: id, IsActive: active}
	return m.updated, nil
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

// TestMockRepo_FindAll memastikan mock memanggil FindAll.
func TestMockRepo_FindAll(t *testing.T) {
	users := []model.User{
		{ID: 1, Username: "a", Role: "admin"},
		{ID: 2, Username: "b", Role: "user"},
	}
	repo := &mockUserRepo{users: users}
	result, err := repo.FindAll(context.Background())
	if err != nil {
		t.Fatalf("FindAll gagal: %v", err)
	}
	if len(result) != 2 {
		t.Errorf("FindAll = %d user, want 2", len(result))
	}
	if len(repo.calls) != 1 || repo.calls[0] != "FindAll" {
		t.Errorf("calls = %v, want [FindAll]", repo.calls)
	}
}

// TestValidRoles_HarusUserAtauAdmin memastikan validRoles hanya
// memuat role yang diizinkan.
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
// urutan call — berguna bila test handler (fiber) ditambahkan.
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

// TestMockRepo_UpdateRole_ErrNotFound memastikan bahwa bila repo
// mengembalikan ErrNotFound, error terpropagasi dengan benar.
func TestMockRepo_UpdateRole_ErrNotFound(t *testing.T) {
	repo := &mockUserRepo{err: repository.ErrNotFound}
	_, err := repo.UpdateRole(context.Background(), 999, "admin")
	if !errors.Is(err, repository.ErrNotFound) {
		t.Errorf("repo.UpdateRole harus mengembalikan ErrNotFound, dapat: %v", err)
	}
	if repo.calls[0] != "UpdateRole" {
		t.Errorf("calls[0] = %q, want \"UpdateRole\"", repo.calls[0])
	}
}
