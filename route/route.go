// Package route: daftar alamat (Frameworks & Drivers).
// Tidak ada logika bisnis, query, atau validasi di sini —
// hanya pemetaan URL ke method pada service.
package route

import (
	"context"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/swagger"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-students/app/service"
	"api-students/helper"
	"api-students/middleware"
)

// Dependencies adalah seluruh dependensi yang dibutuhkan Register.
// Dipusatkan di struct agar menambah service tidak berarti menambah
// argumen Register satu per satu.
type Dependencies struct {
	Pool                *pgxpool.Pool
	JWT                 *helper.JWTManager
	StudentService      *service.StudentService
	AuthService         *service.AuthService
	AdminService        *service.AdminService
	CourseService       *service.CourseService
	SupervisorService   *service.SupervisorService
	NotificationService *service.NotificationService

	// EnableSwagger menyalakan Swagger UI di /swagger. Di production
	// sebaiknya dimatikan: dokumentasi lengkap adalah peta gratis bagi
	// penyerang.
	EnableSwagger bool
}

// Register memetakan URL ke method pada service.
func Register(app *fiber.App, deps Dependencies) {
	if deps.EnableSwagger {
		// Swagger UI: http://localhost:<port>/swagger/index.html
		app.Get("/swagger/*", swagger.HandlerDefault)
	}

	// Global rate limiter: 100 request/menit per IP untuk SELURUH
	// endpoint. Dipasang sebelum route agar mencakup semua path.
	// Ini jaring pengaman terakhir — limit spesifik per-endpoint
	// (login, register, refresh) bekerja lebih ketat di atasnya.
	app.Use(middleware.GlobalRateLimiter())

	app.Get("/", func(c *fiber.Ctx) error {
		return c.SendString("Hello, World!")
	})

	api := app.Group("/api/v1")

	// --- publik ---
	api.Get("/health", healthCheck(deps.Pool))

	// --- autentikasi (publik, kecuali /me) ---
	// RequireJSON dipasang agar POST /auth/* hanya menerima body JSON;
	// GET /auth/me tak bermasalah (method dengan body saja dicek).
	auth := api.Group("/auth", middleware.RequireJSON)
	auth.Post("/register", middleware.RegisterRateLimiter(), deps.AuthService.Register)
	auth.Post("/login", middleware.LoginRateLimiter(), deps.AuthService.Login)
	auth.Post("/refresh", middleware.RefreshRateLimiter(), deps.AuthService.Refresh)
	auth.Post("/logout", deps.AuthService.Logout)
	// /me wajib memakai access token — middleware.RequireAuth
	// memeriksa JWT dan menyimpan identitas di Locals.
	auth.Get("/me", middleware.RequireAuth(deps.JWT), deps.AuthService.Me)
	// /change-password juga wajib token (perlu tahu siapa yang login).
	// Setelah perubahan, semua refresh token dicabut (lihat
	// AuthService.ChangePassword).
	auth.Post("/change-password",
		middleware.RequireAuth(deps.JWT), deps.AuthService.ChangePassword)

	// --- wajib login (tugas mandiri modul 5) ---
	// RequireAuth SEBELUM handler agar request tanpa token mendapat
	// 401 (bukan 415 dari RequireJSON, karena RequireJSON hanya
	// mengecek method dengan body).
	students := api.Group("/students",
		middleware.RequireAuth(deps.JWT), middleware.RequireJSON)
	students.Get("/", deps.StudentService.List)
	students.Get("/cursor", deps.StudentService.ListCursor)
	students.Get("/:id", deps.StudentService.Get)
	students.Post("/", deps.StudentService.Create)
	students.Put("/:id", deps.StudentService.Replace)
	students.Patch("/:id", deps.StudentService.Patch)
	students.Delete("/:id", deps.StudentService.Delete)

	// --- modul 9: kelas dan KRS (transactions & concurrency) ---
	// "/mine" didaftarkan SEBELUM "/:id". Fiber mencocokkan sesuai
	// urutan pendaftaran; bila dibalik, "mine" dianggap sebagai :id.
	courses := api.Group("/courses",
		middleware.RequireJSON,
		middleware.RequireAuth(deps.JWT))
	courses.Get("/", deps.CourseService.List)
	courses.Get("/mine", deps.CourseService.Mine)
	courses.Get("/:id", deps.CourseService.Get)
	courses.Post("/:id/enroll", deps.CourseService.Enroll)
	courses.Delete("/:id/enroll", deps.CourseService.Drop)

	enrollments := api.Group("/enrollments",
		middleware.RequireJSON,
		middleware.RequireAuth(deps.JWT))
	enrollments.Post("/swap", deps.CourseService.Swap)

	// Ubah kuota: admin (repo ini memakai role-based auth, bukan tabel
	// permission seperti contoh modul — endpoint modul yang dilindungi
	// permission course:manage dipasang di balik RequireRole("admin")).
	// PATCH /courses/:id terpisah dari grup di atas agar RequireRole
	// hanya dipasang di sini, tanpa memengaruhi endpoint lain.
	courses.Patch("/:id",
		middleware.RequireAuth(deps.JWT),
		middleware.RequireRole("admin"),
		deps.CourseService.UpdateQuota)

	// --- D.2: pembimbing tugas akhir ---
	// Seluruh endpoint admin-only. "/switch" didaftarkan SEBELUM "/:id"
	// (Fiber mencocokkan sesuai urutan); keduanya beda panjang segmen
	// sehingga sebenarnya tak bentrok, tapi urutan ini menjaga aturan
	// yang sama dengan grup /courses di atas.
	supervisors := api.Group("/supervisors",
		middleware.RequireAuth(deps.JWT),
		middleware.RequireRole("admin"),
		middleware.RequireJSON)
	supervisors.Get("/:id", deps.SupervisorService.Get)
	supervisors.Post("/switch", deps.SupervisorService.Switch)
	supervisors.Post("/:id/assign", deps.SupervisorService.Assign)
	supervisors.Patch("/:id", deps.SupervisorService.UpdateQuota)

	// --- modul 6: authorization (role-based) ---
	// Urutan middleware penting: RequireAuth TERLEBIH DULU
	// (verifikasi JWT, isi Locals), kemudian RequireRole ("admin").
	// Tanpa RequireAuth di depan, helper.CurrentUser di RequireRole
	// akan mengembalikan ok=false dan semua request menjadi 401
	// yang tidak informatif.
	admin := api.Group("/admin",
		middleware.RequireAuth(deps.JWT),
		middleware.RequireRole("admin"),
		middleware.RequireJSON)
	admin.Get("/users", deps.AdminService.ListUsers)
	admin.Get("/users/cursor", deps.AdminService.ListUsersCursor)
	admin.Put("/users/:id/role", deps.AdminService.UpdateRole)
	admin.Put("/users/:id/active", deps.AdminService.SetActive)

	// --- modul 11: notifikasi (diisi oleh worker, dibaca lewat API) ---
	notifications := api.Group("/notifications",
		middleware.RequireJSON,
		middleware.RequireAuth(deps.JWT))
	notifications.Get("/mine", deps.NotificationService.Mine)

	// Proyek ini memakai role-based auth (bukan tabel permission),
	// jadi /admin/queue dipasang di balik RequireRole("admin") seperti
	// endpoint admin lain.
	admin.Get("/queue", deps.NotificationService.Monitor)
}

// healthCheck melaporkan kondisi layanan beserta databasenya.
func healthCheck(pool *pgxpool.Pool) fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.UserContext(), 2*time.Second)
		defer cancel()

		if err := pool.Ping(ctx); err != nil {
			return helper.ServiceUnavailable("database tidak dapat dihubungi")
		}
		return helper.Success(c, fiber.StatusOK, "server dan database berjalan", nil)
	}
}
