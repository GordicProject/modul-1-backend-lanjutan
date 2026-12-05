// main.go: titik masuk aplikasi (layer Frameworks & Drivers).
// Hanya berisi URUTAN PERAKITAN. Tidak ada logika bisnis,
// tidak ada query, dan tidak ada satu pun handler di sini.
//
// Modul 11: satu kode, dua proses —
//   go run . -role=api    hanya HTTP
//   go run . -role=worker hanya relay outbox + worker Asynq
//   go run . -role=all    keduanya (bawaan)
package main

import (
	"context"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/hibiken/asynq"
	"github.com/jackc/pgx/v5/pgxpool"

	"api-students/app/repository"
	"api-students/app/service"
	_ "api-students/docs" // hasil swag init; mendaftarkan spesifikasi ke swagger
	"api-students/config"
	"api-students/database"
	"api-students/helper"
	"api-students/route"
)

// minSecretLength: JWT_SECRET minimal 32 karakter. Secret pendek
// dapat ditebak dan memungkinkan token dipalsukan. `openssl rand -hex 32`
// menghasilkan 64 karakter, jauh di atas ambang ini.
const minSecretLength = 32

// Blok komentar di bawah ini adalah informasi UMUM dokumentasi API. swag
// hanya membacanya dari file yang disebut pada flag -g (bawaannya main.go).
//
// @title API KRS Praktikum Backend Lanjut
// @version 1.0
// @description API pendaftaran kelas (KRS), ulasan kelas, dan notifikasi.
// @description Seluruh endpoint selain /auth memerlukan access token.
// @BasePath /api/v1
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Isi dengan: Bearer <access_token>
func main() {
	// 1. Konfigurasi dan logger
	config.LoadEnv()
	logger := config.NewLogger()

	// 2. Peran proses ini (API, worker, atau keduanya)
	role := flag.String("role", config.GetEnv("APP_ROLE", "all"), "api | worker | all")
	flag.Parse()

	runAPI := *role == "api" || *role == "all"
	runWorker := *role == "worker" || *role == "all"
	if !runAPI && !runWorker {
		logger.Error("role tidak dikenal", slog.String("role", *role))
		os.Exit(1)
	}

	// 3. Rahasia diperiksa SEBELUM server menyala: gagal seketika lebih
	// baik daripada berjalan dengan token yang mudah dipalsukan.
	jwtSecret := config.GetEnv("JWT_SECRET", "")
	if len(jwtSecret) < minSecretLength {
		logger.Error("JWT_SECRET tidak diisi atau terlalu pendek",
			slog.Int("minimal_karakter", minSecretLength))
		os.Exit(1)
	}

	// 4. Database
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx)
	if err != nil {
		logger.Error("gagal terhubung ke database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	var app *fiber.App
	if runAPI {
		app = startAPI(logger, jwtSecret, pool)
		if app == nil {
			os.Exit(1)
		}
	}

	var stopWorker func()
	if runWorker {
		stopWorker = startWorker(ctx, logger, pool)
		if stopWorker == nil {
			os.Exit(1)
		}
	}

	logger.Info("aplikasi berjalan", slog.String("role", *role))
	<-ctx.Done()

	// Urutan berhenti: pintu masuk (HTTP) dulu, baru pekerja di belakangnya.
	if app != nil {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := app.ShutdownWithContext(shutdownCtx); err != nil {
			logger.Error("gagal menutup server HTTP dengan rapi", slog.String("error", err.Error()))
		}
	}
	if stopWorker != nil {
		stopWorker()
	}
	logger.Info("aplikasi berhenti dengan rapi")
}

// startAPI menyiapkan seluruh kebutuhan HTTP. Mengembalikan nil bila gagal.
func startAPI(logger *slog.Logger, jwtSecret string, pool *pgxpool.Pool) *fiber.App {
	// Perakitan dari dalam ke luar: repository -> service
	studentRepository := repository.NewStudentRepository(pool)
	userRepository := repository.NewUserRepository(pool)
	tokenRepository := repository.NewTokenRepository(pool)

	studentService := service.NewStudentService(studentRepository)

	jwtManager := helper.NewJWTManager(
		jwtSecret,
		config.GetEnv("JWT_ISSUER", "praktikum-backend"),
		time.Duration(config.GetEnvInt("JWT_ACCESS_TTL_MINUTES", 15))*time.Minute,
	)
	authService := service.NewAuthService(
		userRepository, tokenRepository, jwtManager,
		time.Duration(config.GetEnvInt("JWT_REFRESH_TTL_DAYS", 7))*24*time.Hour,
	)
	adminService := service.NewAdminService(userRepository)

	// Modul 9: kelas & KRS. Repository menerima DBTX (di sini pool);
	// TxManager adalah satu-satunya tempat transaction dibuka.
	courseRepository := repository.NewCourseRepository(pool)
	outboxRepository := repository.NewOutboxRepository(pool)
	notificationRepository := repository.NewNotificationRepository(pool)
	txManager := repository.NewTxManager(pool)
	courseService := service.NewCourseService(courseRepository, outboxRepository, txManager)

	// D.2: pembimbing tugas akhir (quota + relasi bimbingan).
	supervisorRepository := repository.NewSupervisorRepository(pool)
	supervisorService := service.NewSupervisorService(supervisorRepository, txManager)

	// Modul 11: notifikasi. Inspector hanya MEMBACA keadaan queue dan
	// tidak menghubungi Redis saat dibuat, sehingga API tetap bisa
	// menyala walau Redis mati.
	inspector := asynq.NewInspector(config.RedisOpt())
	notificationService := service.NewNotificationService(
		notificationRepository, outboxRepository, inspector)

	// 5. Aplikasi
	app := config.NewApp(logger, route.Dependencies{
		Pool:                pool,
		JWT:                 jwtManager,
		StudentService:      studentService,
		AuthService:         authService,
		AdminService:        adminService,
		CourseService:       courseService,
		SupervisorService:   supervisorService,
		NotificationService: notificationService,
		EnableSwagger:       config.GetEnv("SWAGGER_ENABLED", "false") == "true",
	})

	// Sumber daya yang dibuka di sini ditutup setelah server HTTP berhenti.
	app.Hooks().OnShutdown(func() error {
		return inspector.Close()
	})

	port := config.GetEnv("APP_PORT", "8081")
	go func() {
		if err := app.Listen(":" + port); err != nil {
			logger.Error("server berhenti", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()
	logger.Info("HTTP berjalan", slog.String("port", port))
	return app
}
