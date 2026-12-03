// main.go: titik masuk aplikasi (layer Frameworks & Drivers).
// Hanya berisi URUTAN PERAKITAN. Tidak ada logika bisnis,
// tidak ada query, dan tidak ada satu pun handler di sini.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"api-students/app/repository"
	"api-students/app/service"
	"api-students/config"
	"api-students/database"
	"api-students/helper"
	"api-students/route"
)

// minSecretLength: JWT_SECRET minimal 32 karakter. Secret pendek
// dapat ditebak dan memungkinkan token dipalsukan. `openssl rand -hex 32`
// menghasilkan 64 karakter, jauh di atas ambang ini.
const minSecretLength = 32

func main() {
	// 1. Konfigurasi dan logger
	config.LoadEnv()
	logger := config.NewLogger()

	// 2. Rahasia diperiksa SEBELUM server menyala: gagal seketika lebih
	// baik daripada berjalan dengan token yang mudah dipalsukan.
	jwtSecret := config.GetEnv("JWT_SECRET", "")
	if len(jwtSecret) < minSecretLength {
		logger.Error("JWT_SECRET tidak diisi atau terlalu pendek",
			slog.Int("minimal_karakter", minSecretLength))
		os.Exit(1)
	}

	// 3. Database
	ctx := context.Background()
	pool, err := database.NewPool(ctx)
	if err != nil {
		logger.Error("gagal terhubung ke database", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer pool.Close()

	// 4. Perakitan dari dalam ke luar: repository -> service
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
	txManager := repository.NewTxManager(pool)
	courseService := service.NewCourseService(courseRepository, txManager)

	// D.2: pembimbing tugas akhir (quota + relasi bimbingan).
	supervisorRepository := repository.NewSupervisorRepository(pool)
	supervisorService := service.NewSupervisorService(supervisorRepository, txManager)

	// 5. Aplikasi
	app := config.NewApp(logger, route.Dependencies{
		Pool:           pool,
		JWT:            jwtManager,
		StudentService: studentService,
		AuthService:    authService,
		AdminService:   adminService,
		CourseService:  courseService,
		SupervisorService: supervisorService,
	})
	port := config.GetEnv("APP_PORT", "8081")

	go func() {
		if err := app.Listen(":" + port); err != nil {
			logger.Error("server berhenti", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()
	logger.Info("server berjalan", slog.String("port", port))

	// 6. Graceful shutdown: tunggu Ctrl+C, lalu beri waktu request
	// yang sedang berjalan untuk selesai.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("sinyal berhenti diterima, menutup server")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		logger.Error("gagal menutup server dengan rapi", slog.String("error", err.Error()))
	}
	logger.Info("server berhenti dengan rapi")
}
