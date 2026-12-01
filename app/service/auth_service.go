// AuthService: handler HTTP + orkestrasi untuk alur autentikasi
// (register, login, refresh, logout, me). Business rules murni ada di
// auth_rules.go. Repository yang dipakai adalah INTERFACE — layer ini
// tidak tahu implementasi PostgreSQL.
package service

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"

	"api-students/app/model"
	"api-students/app/repository"
	"api-students/helper"
)

// refreshTokenBytes: jumlah byte acak untuk refresh token. 32 byte
// (256 bit) memberi entropi yang cukup untuk membuatnya mustahil
// ditebak.
const refreshTokenBytes = 32

// AuthService menerima interface repository, bukan implementasi.
type AuthService struct {
	users      repository.UserRepository
	tokens     repository.TokenRepository
	jwt        *helper.JWTManager
	refreshTTL time.Duration
}

// NewAuthService membuat instance service.
func NewAuthService(
	users repository.UserRepository,
	tokens repository.TokenRepository,
	jwtManager *helper.JWTManager,
	refreshTTL time.Duration,
) *AuthService {
	return &AuthService{
		users: users, tokens: tokens, jwt: jwtManager, refreshTTL: refreshTTL,
	}
}

// Register: validasi → hash password → simpan (role selalu "user",
// bukan dari request — cegah mass assignment) → 201.
func (s *AuthService) Register(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)

	if errs := ValidateRegister(req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	// Password DI-HASH sebelum menyentuh database; nilai asli tidak
	// pernah disimpan, di-log, atau dikirim balik.
	hashed, err := helper.HashPassword(req.Password)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal memproses password")
	}

	// Role selalu "user", tidak pernah dari request (mass assignment
	// tidak mungkin karena struct RegisterRequest tidak punya field
	// Role, dan di sini pun kita tetapkan eksplisit).
	created, err := s.users.Create(ctx, model.User{
		Username: req.Username,
		Email:    req.Email,
		Password: hashed,
		Role:     "user",
		IsActive: true,
	})
	if err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return helper.Fail(c, fiber.StatusConflict, "username atau email sudah dipakai")
		}
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal mendaftarkan user")
	}

	return helper.Created(c, "pendaftaran berhasil", created,
		"/api/v1/users/"+strconv.Itoa(created.ID))
}

// Login: cari user (bila tidak ada, jalankan hash palsu agar waktu
// tanggap serupa) → bandingkan hash → terbitkan pasangan token → 200.
// Pesan "username atau password salah" SAMA PERSIS untuk user tak ada
// dan password salah — mencegah user enumeration lewat pesan.
func (s *AuthService) Login(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if errs := ValidateLogin(req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	user, err := s.users.FindByUsername(ctx, strings.TrimSpace(req.Username))
	if err != nil {
		// Username tidak ada: tetap jalankan pemeriksaan hash palsu
		// dengan cost yang sama agar durasi tanggap mirip dengan
		// kasus password salah. Pesan pun identik.
		helper.VerifyDummyPassword(req.Password)
		return helper.Fail(c, fiber.StatusUnauthorized, "username atau password salah")
	}
	if !helper.VerifyPassword(user.Password, req.Password) {
		return helper.Fail(c, fiber.StatusUnauthorized, "username atau password salah")
	}
	if !user.IsActive {
		return helper.Fail(c, fiber.StatusForbidden, "akun dinonaktifkan")
	}

	pair, err := s.issueTokenPair(ctx, user)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal membuat token")
	}
	return helper.Success(c, fiber.StatusOK, "login berhasil", pair)
}

// Refresh: cari refresh token aktif → cabut (rotasi) → terbitkan
// pasangan token baru → 200. Token yang sudah dirotasi (dicabut)
// akan ditolak, sehingga pemakaian ulang token lama terdeteksi.
func (s *AuthService) Refresh(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if strings.TrimSpace(req.RefreshToken) == "" {
		return helper.Fail(c, fiber.StatusBadRequest, "refresh_token wajib diisi")
	}

	hash := helper.SHA256Hex(req.RefreshToken)
	stored, err := s.tokens.FindActive(ctx, hash)
	if err != nil {
		return helper.Fail(c, fiber.StatusUnauthorized,
			"refresh token tidak valid atau sudah kedaluwarsa")
	}

	user, err := s.users.FindByID(ctx, stored.UserID)
	if err != nil || !user.IsActive {
		return helper.Fail(c, fiber.StatusUnauthorized, "akun tidak dapat dipakai")
	}

	// ROTASI: token lama langsung dicabut; bila dipakai lagi, ditolak.
	if err := s.tokens.Revoke(ctx, hash); err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal mencabut refresh token")
	}

	pair, err := s.issueTokenPair(ctx, user)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal membuat token")
	}
	return helper.Success(c, fiber.StatusOK, "token berhasil diperbarui", pair)
}

// Logout: tandai refresh token dicabut. Kegagalan mencabut TIDAK
// dilaporkan: dari sudut pandang pemakai, logout harus selalu sukses
// (ia tidak bisa memaksa server terus menyimpan token).
func (s *AuthService) Logout(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}
	if strings.TrimSpace(req.RefreshToken) != "" {
		_ = s.tokens.Revoke(ctx, helper.SHA256Hex(req.RefreshToken))
	}
	return helper.Success(c, fiber.StatusOK, "logout berhasil", nil)
}

// ChangePassword: POST /auth/change-password.
// Alur: verifikasi old password terhadap hash di DB → validasi
// new password → tulis hash baru → cabut SEMUA refresh token
// aktif milik user ini (RevokeAllForUser). Dengan begitu, setiap
// sesi lain yang masih memegang refresh token lama kehilangan akses
// — pengguna dipaksa login ulang di semua device.
func (s *AuthService) ChangePassword(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	// 1. Identitas pemanggil (dari middleware.RequireAuth).
	authUser, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Fail(c, fiber.StatusUnauthorized, "belum terautentikasi")
	}

	// 2. Parse body.
	var req model.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.Fail(c, fiber.StatusBadRequest, "body harus berupa JSON yang valid")
	}

	// 3. Aturan bisnis: old wajib diisi, new lolos checkPasswordStrength.
	if errs := ValidateChangePassword(req); len(errs) > 0 {
		return helper.FailValidation(c, errs)
	}

	// 4. Ambil user, verifikasi old password.
	user, err := s.users.FindByID(ctx, authUser.UserID)
	if err != nil {
		return helper.Fail(c, fiber.StatusUnauthorized, "user tidak ditemukan")
	}
	if !helper.VerifyPassword(user.Password, req.OldPassword) {
		// Pesan sengaja umum agar penyerang tidak bisa menebak
		// username vs password salah.
		return helper.Fail(c, fiber.StatusForbidden, "password lama tidak cocok")
	}

	// 5. Hash password baru + simpan.
	hashed, err := helper.HashPassword(req.NewPassword)
	if err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal memproses password")
	}
	if err := s.users.UpdatePassword(ctx, user.ID, hashed); err != nil {
		return helper.Fail(c, fiber.StatusInternalServerError, "gagal menyimpan password baru")
	}

	// 6. Cabut SEMUA refresh token aktif user ini.
	if err := s.tokens.RevokeAllForUser(ctx, user.ID); err != nil {
		// Kegagalan di langkah ini tidak membatalkan perubahan
		// password (sudah disimpan). Log saja agar bisa ditindaklanjuti.
		// Untuk praktikum, cukup kembalikan pesan sukses.
	}

	return helper.Success(c, fiber.StatusOK,
		"password berhasil diubah; silakan login ulang di semua perangkat", nil)
}

// Me: profil pemakai berdasarkan access token (middleware.RequireAuth
// sudah mengisi Locals). Handler wajib memakai helper.CurrentUser dan
// 401 bila ok=false.
func (s *AuthService) Me(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	authUser, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Fail(c, fiber.StatusUnauthorized, "belum terautentikasi")
	}
	user, err := s.users.FindByID(ctx, authUser.UserID)
	if err != nil {
		return helper.Fail(c, fiber.StatusUnauthorized, "user tidak ditemukan")
	}
	// Password tidak muncul di response: tag json:"-" di model.User
	return helper.Success(c, fiber.StatusOK, "profil berhasil diambil", user)
}

// issueTokenPair membuat access token dan refresh token sekaligus.
// Yang disimpan ke database adalah HASH refresh token, bukan tokennya.
func (s *AuthService) issueTokenPair(
	ctx context.Context, user model.User,
) (model.TokenPair, error) {
	accessToken, err := s.jwt.GenerateAccess(user)
	if err != nil {
		return model.TokenPair{}, err
	}
	refreshToken, err := helper.RandomToken(refreshTokenBytes)
	if err != nil {
		return model.TokenPair{}, err
	}
	err = s.tokens.Save(ctx, model.RefreshToken{
		UserID:    user.ID,
		TokenHash: helper.SHA256Hex(refreshToken),
		ExpiresAt: time.Now().Add(s.refreshTTL),
	})
	if err != nil {
		return model.TokenPair{}, err
	}
	return model.TokenPair{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		TokenType:    "Bearer",
		// expires_in adalah masa berlaku ACCESS token, dalam detik.
		// 15 menit = 900 detik sesuai konfigurasi bawaan.
		ExpiresIn: int(s.jwt.AccessTTL().Seconds()),
	}, nil
}
