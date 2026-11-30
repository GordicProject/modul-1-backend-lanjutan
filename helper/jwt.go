package helper

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"api-students/app/model"
)

// ErrInvalidToken: token tidak valid (signature salah, format salah,
// issuer salah, atau expired secara umum).
// ErrExpiredToken: token valid secara format tetapi sudah lewat masa
// berlakunya. Disediakan terpisah agar middleware bisa memberi pesan
// "kedaluwarsa" (client tahu harus panggil /auth/refresh) vs "tidak
// valid" (client harus login ulang).
var (
	ErrInvalidToken = errors.New("token tidak valid")
	ErrExpiredToken = errors.New("token sudah kedaluwarsa")
)

// accessClaims: isi access token. username dan role ditambahkan agar
// middleware tidak perlu bertanya ke database di setiap request —
// identitasnya sudah terbaca langsung dari token.
//
// PENTING: jangan taruh data sensitif di sini. Payload JWT hanya di-
// encode (base64url), BUKAN dienkripsi. Siapa pun bisa membacanya.
type accessClaims struct {
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

// JWTManager membuat dan memeriksa access token (JWT HS256).
// Secret diterima dari luar (bukan membaca config) untuk menghindari
// import cycle antara helper -> config.
type JWTManager struct {
	secret    []byte
	issuer    string
	accessTTL time.Duration
}

// NewJWTManager membuat instance. accessTTL menentukan masa berlaku
// access token (umumnya 15 menit — pendek, agar bila dicuri jendelanya
// kecil; refresh token yang berumur panjang disimpan di server).
func NewJWTManager(secret, issuer string, accessTTL time.Duration) *JWTManager {
	return &JWTManager{secret: []byte(secret), issuer: issuer, accessTTL: accessTTL}
}

// AccessTTL mengembalikan durasi masa berlaku access token.
func (m *JWTManager) AccessTTL() time.Duration { return m.accessTTL }

// GenerateAccess membuat access token berumur pendek untuk user.
func (m *JWTManager) GenerateAccess(u model.User) (string, error) {
	now := time.Now()
	claims := accessClaims{
		Username: u.Username,
		Role:     u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			// Subject adalah id user (string) — dipakai handler untuk
			// tahu siapa yang sedang login tanpa bertanya ke database.
			Subject:   strconv.Itoa(u.ID),
			Issuer:    m.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTTL)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

// Parse memeriksa tanda tangan, masa berlaku, dan issuer token.
// Mengembalikan model.AuthUser bila valid, atau ErrInvalidToken /
// ErrExpiredToken bila tidak.
func (m *JWTManager) Parse(tokenString string) (model.AuthUser, error) {
	claims := &accessClaims{}
	token, err := jwt.ParseWithClaims(tokenString, claims,
		func(t *jwt.Token) (any, error) {
			// PEMERIKSAAN WAJIB: pastikan algoritmanya memang HMAC.
			// Tanpa ini, token ber-"alg":"none" atau algoritma yang
			// tertukar akan lolos — penyerang membuat token tanpa
			// tanda tangan dan server menerimanya.
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("algoritma tidak diharapkan: %v", t.Header["alg"])
			}
			return m.secret, nil
		},
		jwt.WithIssuer(m.issuer),
		jwt.WithExpirationRequired(), // tolak token tanpa exp
	)
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return model.AuthUser{}, ErrExpiredToken
		}
		return model.AuthUser{}, ErrInvalidToken
	}
	if !token.Valid {
		return model.AuthUser{}, ErrInvalidToken
	}

	userID, err := strconv.Atoi(claims.Subject)
	if err != nil {
		return model.AuthUser{}, ErrInvalidToken
	}
	return model.AuthUser{
		UserID:   userID,
		Username: claims.Username,
		Role:     claims.Role,
	}, nil
}
