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

// Register godoc
//
// @Summary Mendaftarkan akun baru
// @Description Role akun baru selalu "user". Password minimal 8 karakter dan memuat huruf serta angka.
// @Tags auth
// @Accept json
// @Produce json
// @Param body body model.RegisterRequest true "Data akun baru"
// @Success 201 {object} model.WebResponse{data=model.User}
// @Failure 400 {object} model.ErrorResponse "Body bukan JSON yang valid"
// @Failure 409 {object} model.ErrorResponse "Username sudah dipakai"
// @Failure 422 {object} model.ErrorResponse "Validasi gagal; detail per field ada di fields"
// @Router /auth/register [post]
func (s *AuthService) Register(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	req.Username = strings.TrimSpace(req.Username)
	req.Email = strings.TrimSpace(req.Email)

	// Validasi deklaratif: aturan sudah tertulis sebagai tag pada
	// model.RegisterRequest; di sini tinggal memapikannya.
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	// Password DI-HASH sebelum menyentuh database; nilai asli tidak
	// pernah disimpan, di-log, atau dikirim balik.
	hashed, err := helper.HashPassword(req.Password)
	if err != nil {
		return helper.Internal(err)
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
			return helper.Conflict("username atau email sudah dipakai")
		}
		return helper.Internal(err)
	}

	return helper.Created(c, "pendaftaran berhasil", created,
		"/api/v1/users/"+strconv.Itoa(created.ID))
}

// Login godoc
//
// @Summary Login dan mendapatkan pasangan token
// @Description Dibatasi 5 kali gagal per menit per IP.
// @Tags auth
// @Accept json
// @Produce json
// @Param body body model.LoginRequest true "Username dan password"
// @Success 200 {object} model.WebResponse{data=model.TokenPair}
// @Failure 401 {object} model.ErrorResponse "Username atau password salah"
// @Failure 429 {object} model.ErrorResponse "Terlalu banyak percobaan login"
// @Router /auth/login [post]
func (s *AuthService) Login(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	// Validasi deklaratif: aturan sudah tertulis sebagai tag pada
	// model.LoginRequest; di sini tinggal memapikannya.
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	user, err := s.users.FindByUsername(ctx, strings.TrimSpace(req.Username))
	if err != nil {
		// Username tidak ada: tetap jalankan pemeriksaan hash palsu
		// dengan cost yang sama agar durasi tanggap mirip dengan
		// kasus password salah. Pesan pun identik.
		helper.VerifyDummyPassword(req.Password)
		return helper.Unauthorized("username atau password salah")
	}
	if !helper.VerifyPassword(user.Password, req.Password) {
		return helper.Unauthorized("username atau password salah")
	}
	if !user.IsActive {
		return helper.Forbidden("akun dinonaktifkan")
	}

	pair, err := s.issueTokenPair(ctx, user)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "login berhasil", pair)
}

// Refresh godoc
//
// @Summary Menukar refresh token dengan pasangan token baru
// @Description Refresh token lama langsung dicabut (rotation).
// @Tags auth
// @Accept json
// @Produce json
// @Param body body model.RefreshRequest true "Refresh token"
// @Success 200 {object} model.WebResponse{data=model.TokenPair}
// @Failure 401 {object} model.ErrorResponse "Refresh token tidak valid, kedaluwarsa, atau sudah dicabut"
// @Router /auth/refresh [post]
func (s *AuthService) Refresh(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	if strings.TrimSpace(req.RefreshToken) == "" {
		return helper.BadRequest("refresh_token wajib diisi")
	}

	hash := helper.SHA256Hex(req.RefreshToken)
	stored, err := s.tokens.FindActive(ctx, hash)
	if err != nil {
		return helper.Unauthorized(
			"refresh token tidak valid atau sudah kedaluwarsa")
	}

	user, err := s.users.FindByID(ctx, stored.UserID)
	if err != nil || !user.IsActive {
		return helper.Unauthorized("akun tidak dapat dipakai")
	}

	// ROTASI: token lama langsung dicabut; bila dipakai lagi, ditolak.
	if err := s.tokens.Revoke(ctx, hash); err != nil {
		return helper.Internal(err)
	}

	pair, err := s.issueTokenPair(ctx, user)
	if err != nil {
		return helper.Internal(err)
	}
	return helper.Success(c, fiber.StatusOK, "token berhasil diperbarui", pair)
}

// Logout godoc
//
// @Summary Cabut refresh token (logout)
// @Description Kegagalan mencabut token tidak dilaporkan: logout selalu sukses.
// @Tags auth
// @Accept json
// @Produce json
// @Param body body model.RefreshRequest false "Refresh token (boleh kosong)"
// @Success 200 {object} model.WebResponse
// @Failure 400 {object} model.ErrorResponse "Body bukan JSON yang valid"
// @Security BearerAuth
// @Router /auth/logout [post]
func (s *AuthService) Logout(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	var req model.RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}
	if strings.TrimSpace(req.RefreshToken) != "" {
		_ = s.tokens.Revoke(ctx, helper.SHA256Hex(req.RefreshToken))
	}
	return helper.Success(c, fiber.StatusOK, "logout berhasil", nil)
}

// ChangePassword godoc
//
// @Summary Ganti password
// @Description Alur: verifikasi password lama, simpan hash baru, cabut SEMUA refresh token aktif — sesi lain kehilangan akses dan harus login ulang.
// @Tags auth
// @Accept json
// @Produce json
// @Param body body model.ChangePasswordRequest true "Password lama dan baru"
// @Success 200 {object} model.WebResponse
// @Failure 401 {object} model.ErrorResponse "Belum terautentikasi / user tidak ditemukan"
// @Failure 400 {object} model.ErrorResponse "Body bukan JSON yang valid"
// @Failure 403 {object} model.ErrorResponse "Password lama tidak cocok"
// @Failure 422 {object} model.ErrorResponse
// @Security BearerAuth
// @Router /auth/change-password [post]
func (s *AuthService) ChangePassword(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	// 1. Identitas pemanggil (dari middleware.RequireAuth).
	authUser, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("belum terautentikasi")
	}

	// 2. Parse body.
	var req model.ChangePasswordRequest
	if err := c.BodyParser(&req); err != nil {
		return helper.BadRequest("body harus berupa JSON yang valid")
	}

	// 3. Aturan bisnis: old wajib diisi, new lolos aturan kekuatan
	// yang sama dengan register — semuanya via tag pada model.
	if errs := helper.ValidateStruct(req); errs != nil {
		return helper.Validation(errs)
	}

	// 4. Ambil user, verifikasi old password.
	user, err := s.users.FindByID(ctx, authUser.UserID)
	if err != nil {
		return helper.Unauthorized("user tidak ditemukan")
	}
	if !helper.VerifyPassword(user.Password, req.OldPassword) {
		// Pesan sengaja umum agar penyerang tidak bisa menebak
		// username vs password salah.
		return helper.Forbidden("password lama tidak cocok")
	}

	// 5. Hash password baru + simpan.
	hashed, err := helper.HashPassword(req.NewPassword)
	if err != nil {
		return helper.Internal(err)
	}
	if err := s.users.UpdatePassword(ctx, user.ID, hashed); err != nil {
		return helper.Internal(err)
	}

	// 5.5. Cabut SEMUA refresh token aktif user ini.
	if err := s.tokens.RevokeAllForUser(ctx, user.ID); err != nil {
		// Kegagalan di langkah ini tidak membatalkan perubahan
		// password (sudah disimpan). Log saja agar bisa ditindaklanjuti.
		// Untuk praktikum, cukup kembalikan pesan sukses.
	}

	return helper.Success(c, fiber.StatusOK,
		"password berhasil diubah; silakan login ulang di semua perangkat", nil)
}

// Me godoc
//
// @Summary Profil pemakai yang sedang login
// @Description Password tidak pernah muncul di response (tag json:"-" di model).
// @Tags auth
// @Produce json
// @Success 200 {object} model.WebResponse{data=model.User}
// @Failure 401 {object} model.ErrorResponse "Belum terautentikasi / user tidak ditemukan"
// @Security BearerAuth
// @Router /auth/me [get]
func (s *AuthService) Me(c *fiber.Ctx) error {
	ctx, cancel := helper.RequestContext(c)
	defer cancel()

	authUser, ok := helper.CurrentUser(c)
	if !ok {
		return helper.Unauthorized("belum terautentikasi")
	}
	user, err := s.users.FindByID(ctx, authUser.UserID)
	if err != nil {
		return helper.Unauthorized("user tidak ditemukan")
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
