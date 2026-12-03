# API Praktikum Backend Lanjut — Modul 10: Advanced API Security

## Deskripsi

Proyek API REST berbasis **Go + Fiber + PostgreSQL** yang mencakup implementasi
keamanan tingkat lanjut untuk modul 10:

### Fitur Modul 10 (implementasi separuh sesuai instruksi)

| Submodul | Status |
|---|---|
| 10.1 JWT & Refresh Token | ✅ Diimplementasikan |
| 10.2 Rate Limiting & Brute Force Protection | ✅ Diimplementasikan |
| 10.3 Middleware Security | ❌ Skip |
| 10.4 Audit Trail & Logging | ❌ Skip |

### Detail Implementasi

#### 10.1 — JWT & Refresh Token

- **Access Token**: JWT (HS256), masa berlaku pendek (default 15 menit),
  memuat `sub` (user ID), `username`, `role`, `iss`, `iat`, `exp`.
- **Refresh Token**: string acak 32 byte (256 bit), disimpan sebagai
  **SHA-256 hash** di tabel `refresh_tokens` — token aslinya tidak
  pernah tersimpan di database.
- **Rotasi**: setiap kali refresh token dipakai, token lama langsung
  dicabut (`revoked_at` diisi). Pemakaian ulang token yang sudah dirotasi
  akan ditolak — mendeteksi token yang dicuri.
- **Logout**: mencabut refresh token aktif. Kegagalan pencabutan tidak
  dilaporkan ke klien.
- **Change Password**: mencabut **semua** refresh token milik user
  (`RevokeAllForUser`), memaksa login ulang di semua perangkat.
- Verifikasi tanda tangan JWT dilakukan di `Parse()` — menolak token
  dengan algoritma selain HMAC (mencegah serangan `alg:none`).
- Masa berlaku access & refresh token dikonfigurasi via `.env`
  (`JWT_ACCESS_TTL_MINUTES`, `JWT_REFRESH_TTL_DAYS`).

#### 10.2 — Rate Limiting & Brute Force Protection

Semua rate limiter menggunakan **Fiber `limiter` middleware**,
berbasis **IP klien** (`c.IP()`), dengan jeda 1 menit.

| Endpoint | Limit | Tujuan |
|---|---|---|
| `POST /auth/login` | 5/menit per IP | Mencegah brute-force password |
| `POST /auth/register` | 3/menit per IP | Mencegah spam akun + resource exhaustion |
| `POST /auth/refresh` | 20/menit per IP | Mencegah abuse token refresh |
| Seluruh API | 100/menit per IP | Jaring pengaman global |

Respons saat limit tercapai: **HTTP 429** + header `Retry-After: 60`.

Proteksi tambahan:
- Login dengan username yang tidak ada tetap menjalankan hash bcrypt
  dummy (waktu respons identik dengan password salah) — mencegah
  **user enumeration** lewat timing.
- Pesan error login seragam: *"username atau password salah"* untuk
  semua kasus (username tak ada, password salah, akun nonaktif).

### Fitur dari Modul Sebelumnya

- CRUD Students (paginasi offset + cursor)
- Autentikasi: register, login, refresh, logout, me, change-password
- Autorisasi berbasis role (admin/user)
- Kursus & KRS (transaction, concurrency, swap)
- Pembimbing Tugas Akhir
- Middleware: CORS terbatas, Helmet, RequestID, Recover, RequestLogger
- Migrations: PostgreSQL

## Struktur Proyek

```
.
├── main.go                  # titik masuk, perakitan aplikasi
├── config/
│   ├── app.go               # rakitan Fiber + ErrorHandler terpusat
│   ├── env.go               # pembaca .env (godotenv)
│   └── logger.go            # logger slog + lumberjack (rotasi log)
├── database/
│   └── postgres.go          # pgxpool.New
├── middleware/
│   ├── middleware.go        # Register (requestid, recover, helmet, CORS, logger)
│   ├── auth.go             # RequireAuth, LoginRateLimiter, RegisterRateLimiter,
│   │                       #   RefreshRateLimiter, GlobalRateLimiter
│   └── role.go            # RequireRole
├── helper/
│   ├── jwt.go             # JWTManager (generate & parse access token)
│   ├── security.go        # bcrypt, RandomToken, SHA256Hex, dummy hash
│   ├── errors.go          # AppError + kode error
│   ├── response.go       # Success, Created, NoContent
│   ├── context.go        # RequestContext, CurrentUser
│   ├── cursor.go          # kursor paginasi
│   ├── validator.go       # validasi deklaratif (go-playground/validator)
│   ├── negotiate.go       # content negotiation
│   └── request.go         # RequestID
├── app/
│   ├── model/             # struct domain + request/response
│   ├── repository/        # layer data akses (PostgreSQL via pgx)
│   └── service/           # handler HTTP + orkestrasi bisnis
├── route/
│   └── route.go          # pemetaan URL → service
├── migrations/           # skema database (SQL)
├── tools/
│   ├── dbq/              # query DB manual
│   ├── loadtest/         # load test
│   ├── mktoken/          # generator token untuk testing
│   └── tokgen/           # generator token
├── .env.example
├── go.mod
└── go.sum
```

## Dependensi Utama

- **github.com/gofiber/fiber/v2** — framework web
- **github.com/golang-jwt/jwt/v5** — JWT
- **github.com/jackc/pgx/v5** — driver PostgreSQL
- **golang.org/x/crypto** — bcrypt
- **github.com/joho/godotenv** — baca .env
- **github.com/go-playground/validator/v10** — validasi deklaratif
- **gopkg.in/natefinch/lumberjack.v2** — rotasi file log

## Cara Menjalankan

Lihat `run.md` di folder yang sama.

## Endpoint Utama (modul 10)

### Auth (publik)

| Method | Path | Rate Limit | Deskripsi |
|---|---|---|---|
| POST | /api/v1/auth/register | 3/min | Daftar akun baru |
| POST | /api/v1/auth/login | 5/min | Login, terima token pair |
| POST | /api/v1/auth/refresh | 20/min | Ganti access + refresh token |
| POST | /api/v1/auth/logout | — | Cabut refresh token |
| GET | /api/v1/auth/me | — | Profil (butuh access token) |
| POST | /api/v1/auth/change-password | — | Ganti password + cabut semua token |

### Students / Courses / Supervisors / Admin

Dilindungi `RequireAuth` (access token JWT) dan/atau `RequireRole("admin")`.
