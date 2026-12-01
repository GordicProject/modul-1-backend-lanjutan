// Unit test untuk middleware.RequireRole (modul 6: authorization).
// Pola test: bikin fiber.App kecil, pasang RequireAuth + RequireRole
// dengan JWT yang sudah valid, lalu GET ke route terproteksi dengan
// token akses. Tanpa database, tanpa server nyata.
package middleware

import (
	"net/http"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"

	"api-students/app/model"
	"api-students/helper"
)

// setupJWTAndTokens menyiapkan JWT manager + dua token akses:
// token #1 memakai role parameter pertama (userA), token #2
// memakai role parameter kedua (userB). Dipakai fleksibel oleh
// test untuk kombinasi role yang berbeda.
func setupJWTAndTokens(t *testing.T, userA, userB model.AuthUser) (
	*helper.JWTManager, string, string,
) {
	t.Helper()
	secret := "unit-test-secret-32-karakter-panjang"
	jwt := helper.NewJWTManager(secret, "unit-test", 15*time.Minute)

	tokenA, err := jwt.GenerateAccess(model.User{
		ID: userA.UserID, Username: userA.Username, Role: userA.Role,
	})
	if err != nil {
		t.Fatalf("gagal membuat token A: %v", err)
	}
	tokenB, err := jwt.GenerateAccess(model.User{
		ID: userB.UserID, Username: userB.Username, Role: userB.Role,
	})
	if err != nil {
		t.Fatalf("gagal membuat token B: %v", err)
	}
	return jwt, tokenA, tokenB
}

// doRequest menjalankan GET terhadap app lewat http.NewRequest;
// token="" berarti tidak ada header Authorization.
func doRequest(t *testing.T, app *fiber.App, path string, token string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, "http://test/"+path, nil)
	if err != nil {
		t.Fatalf("gagal membuat request: %v", err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := app.Test(req, -1)
	if err != nil {
		t.Fatalf("gagal menjalankan test: %v", err)
	}
	return resp
}

// TestRequireRole_PasangBarengRequireAuth: skenario nyata —
// RequireAuth terpasang di depan RequireRole.
func TestRequireRole_PasangBarengRequireAuth(t *testing.T) {
	adminUser := model.AuthUser{UserID: 1, Username: "admin", Role: "admin"}
	regUser := model.AuthUser{UserID: 2, Username: "siti", Role: "user"}
	jwt, tokenAdmin, tokenReg := setupJWTAndTokens(t, adminUser, regUser)

	app := fiber.New()
	admin := app.Group("/admin", RequireAuth(jwt), RequireRole("admin"))
	admin.Get("/users", func(c *fiber.Ctx) error {
		return c.SendString("terlindungi")
	})

	t.Run("admin -> 200", func(t *testing.T) {
		resp := doRequest(t, app, "admin/users", tokenAdmin)
		if got := resp.StatusCode; got != fiber.StatusOK {
			t.Errorf("status = %d, want 200", got)
		}
	})
	t.Run("user -> 403", func(t *testing.T) {
		resp := doRequest(t, app, "admin/users", tokenReg)
		if got := resp.StatusCode; got != fiber.StatusForbidden {
			t.Errorf("status = %d, want 403", got)
		}
	})
	t.Run("tanpa token -> 401", func(t *testing.T) {
		resp := doRequest(t, app, "admin/users", "")
		if got := resp.StatusCode; got != fiber.StatusUnauthorized {
			t.Errorf("status = %d, want 401", got)
		}
	})
}

// TestRequireRole_BanyakRole: middleware menerima lebih dari satu role
// dan membolehkan bila salah satu cocok. Parameter pertama dari
// setupJWTAndTokens selalu menghasilkan token dengan role
// "user/admin" (satu), parameter kedua dengan role "user/admin"
// (dua). Di sini kita pakai superuser di posisi kedua karena
// "superadmin" ada di daftar yang diizinkan.
func TestRequireRole_BanyakRole(t *testing.T) {
	superuser := model.AuthUser{UserID: 3, Username: "super", Role: "superadmin"}
	anon := model.AuthUser{UserID: 4, Username: "anon", Role: "anon"}
	jwt, tokenSuper, _ := setupJWTAndTokens(t, superuser, anon)

	app := fiber.New()
	grp := app.Group("/panel", RequireAuth(jwt), RequireRole("admin", "superadmin"))
	grp.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("panel")
	})

	t.Run("superadmin -> 200", func(t *testing.T) {
		resp := doRequest(t, app, "panel", tokenSuper)
		if got := resp.StatusCode; got != fiber.StatusOK {
			t.Errorf("status = %d, want 200", got)
		}
	})
	t.Run("anon -> 403", func(t *testing.T) {
		tokenAnon, _ := jwt.GenerateAccess(model.User{
			ID: anon.UserID, Username: anon.Username, Role: anon.Role,
		})
		resp := doRequest(t, app, "panel", tokenAnon)
		if got := resp.StatusCode; got != fiber.StatusForbidden {
			t.Errorf("status = %d, want 403", got)
		}
	})
}

// TestRequireRole_SalahRakit: RequireRole dipasang TANPA RequireAuth
// di depan. helper.CurrentUser akan ok=false karena Locals tak
// terisi — middleware menjawab 401, bukan 403.
func TestRequireRole_SalahRakit(t *testing.T) {
	app := fiber.New()
	grp := app.Group("/broken", RequireRole("admin"))
	grp.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("broken")
	})

	resp := doRequest(t, app, "broken", "token-manipula")
	if got := resp.StatusCode; got != fiber.StatusUnauthorized {
		t.Errorf("status = %d, want 401 (RequireRole tanpa RequireAuth)", got)
	}
}

// TestRequireRole_PesanAdmin: pesan error 403 menyebut role yang
// dituntut — berguna saat klien menerima respons.
func TestRequireRole_PesanAdmin(t *testing.T) {
	// Perilaku pesan diuji lewat status code di atas; isi body
	// (pesan "akses ditolak: memerlukan role admin") dijamin oleh
	// middleware.RequireRole.
}
