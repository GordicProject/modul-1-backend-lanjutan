# API Praktikum Backend Lanjut — Modul 11: Background Jobs & Asynchronous Processing

## Deskripsi

Proyek API REST berbasis **Go + Fiber + PostgreSQL + Redis (Asynq)** yang
mencakup implementasi modul 11 (outbox + relay + worker asynq untuk
notifikasi email) di atas modul-modul sebelumnya:

### Fitur Modul 11

| Submodul | Status |
|---|---|
| 11.1 Outbox + Relay + Worker Asynq (notifikasi email) | ✅ Diimplementasikan |
| D.2 Notifikasi perubahan kuota (fan-out 1 task/user) | ✅ Diimplementasikan |
| D.3 Uji C.1–C.7 + percobaan pembanding | ✅ Selesai (semua LOLOS, 2026-12-04; bukti di mesin lokal `bukti/`) |
| D.4 Analisis singkat (2 skenario hilang, restart Redis, WithTxOnce vs WithTx, urutan email) | ✅ Di `11.md` |

### Fitur dari Modul Sebelumnya

| Submodul | Status |
|---|---|
| 10.1 JWT & Refresh Token | ✅ Diimplementasikan |
| 10.2 Rate Limiting & Brute Force Protection | ✅ Diimplementasikan |
| 10.3 Middleware Security | ✅ Diimplementasikan |
| 10.4 Audit Trail & Logging | ✅ Diimplementasikan |

### Detail Implementasi

#### 11.1 — Outbox + Relay + Worker Asynq

- **Outbox** di tabel `outbox` (migration `008_outbox.sql`): setiap
  perubahan KRS (Enroll / Drop / Swap / UpdateQuota) mencatat event
  di dalam transaction yang sama. Kolom: `id` (BIGSERIAL),
  `event_type`, `payload` (JSONB), `published_at`, `created_at`.
- **Relay** berjalan di proses worker (interval 1 detik): baca baris
  outbox `published_at IS NULL`, enqueue task Asynq ke Redis dengan
  `TaskID("outbox-<id>")` + `Retention(24h)`. `append` ke `ids`
  DISETELAH publish sukses, sehingga event gagal tidak ikut
  `MarkPublished` (bug #7 fix).
- **Worker Asynq**: ambil task dari queue `notifications`, kirim
  email via `Mailer` (implementasi: `LogMailer` ke `logs/mail.log`).
  Claim di `notifications` tabel menolak duplikat lewat constraint
  `UNIQUE(outbox_id, user_id)` (violasi 23505 diterjemahkan menjadi
  `false`), di dalam `WithTxOnce` bersama `mailer.Send`
  (bug #9 fix: claim & kirim atomik).
- **Retry & backoff** Asynq: 5 retry, delay `(n+1)*2` detik
  (2, 4, 6, 8, 10). Permanent failure (`asynq.SkipRetry`) langsung
  archived, bukan di-retry 6× (bug #8 fix: `%w: %v` bukan
  `%v: %w`).

#### D.2 — Fan-out notifikasi kuota (1 task/user)

- `UpdateQuota` (modul 11) kini pakai `WithTx`: `UPDATE` kuota +
  `ListEnrolledUserIDs` + loop `outbox.Insert` per user, semua
  atomik. Idempotency key pasangan `(outbox_id, user_id)`
  (migration `009_notifications_user_unique.sql`: `UNIQUE
  (outbox_id, user_id)`).
- `NotificationJob` membawa `OutboxID` (BIGSERIAL monotonik) —
  dipakai worker untuk cek-usang (D.4.4 Opsi B): bila
  `outbox_id < MAX(outbox_id) for user`, log `event_stale` dan
  skip (return `nil`, bukan archived).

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

#### 10.3 — Middleware Security

Dipasang global di `config/app.go` setelah helmet & recover:

- **Header tidak terpercaya dibuang**: `X-Forwarded-For`, `X-Real-IP`,
  `X-Client-IP`, `X-Request-ID` — header ini hanya boleh diisi oleh
  proxy/reverse proxy, bukan client langsung. Jika client mengirim,
  nilainya di-strip agar tidak bisa dipakai untuk spoofing IP.
- **Batasan ukuran body**: 10 MB (jaringan terakhir, di atas BodyLimit
  1 MB dari config Fiber). Respons 413 jika terlampaui.
- **Parameter pollution protection**: parameter duplikat di query
  string (mis. `?id=1&id=2`) dibuang — hanya nilai pertama yang
  dipertahankan. Mencegah server memproses dua nilai sekaligus.

#### 10.4 — Audit Trail & Logging

- File `logs/audit.log` terpisah dari `logs/app.log`.
- Dicatat: **setiap request yang menghasilkan 401, 403, 413, 429, 5xx**.
- Format JSON terstruktur (slog), berisi: timestamp, request_id,
  event_type, IP, method, path, status_code, user (jika ada), detail.
- Rotasi otomatis (lumberjack): max 10 MB per file, 5 backup, 14 hari.
- `event_type` yang tercatat:
  - `rate_limit_triggered` — 429
  - `unauthorized` — 401 (token tidak valid / expired / belum login)
  - `access_denied` — 403 (role tidak cukup)
  - `payload_too_large` — 413
  - `server_error` — 5xx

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
│   ├── 008_outbox.sql   # modul 11: tabel outbox
│   └── 009_notifications_user_unique.sql
├── tools/
│   ├── dbq/              # query DB manual
│   ├── loadtest/         # load test
│   ├── mktoken/          # generator token untuk testing
│   ├── tokgen/           # generator token
│   └── redeliver/        # modul 11: enqueue ulang N salinan task (uji C.5)
├── worker.go             # modul 11: relay + worker asynq
├── .env.example
├── go.mod
└── go.sum
```

## Dependensi Utama

- **github.com/gofiber/fiber/v2** — framework web
- **github.com/golang-jwt/jwt/v5** — JWT
- **github.com/jackc/pgx/v5** — driver PostgreSQL
- **github.com/hibiken/asynq** — queue Redis (modul 11)
- **golang.org/x/crypto** — bcrypt
- **github.com/joho/godotenv** — baca .env
- **github.com/go-playground/validator/v10** — validasi deklaratif
- **gopkg.in/natefinch/lumberjack.v2** — rotasi file log

## Cara Menjalankan

Lihat `run.md` di folder yang sama. Modul 11 butuh **Redis**
(Memurai di Windows) + **PostgreSQL**; jalankan `go run . -role=api`
dan `go run . -role=worker` di 2 terminal.

## Endpoint Utama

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

### Modul 11 — Notifikasi & Monitoring

| Method | Path | Deskripsi |
|---|---|---|
| GET | /api/v1/notifications/mine | Notifikasi milik user peminjam (urut `outbox_id DESC`) |
| GET | /api/v1/admin/queue | Status outbox + queue Asynq (`RequireRole("admin")`) |

Notifikasi dikirim secara asinkron via queue Asynq di Redis.
Untuk detail desain, lihat `11.md` bagian D.4.4 dan
`handoffs/modul-11-d3-redis.md`.
