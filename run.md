# Cara Menjalankan — API Praktikum Backend Lanjut (Modul 11–12)

## Cara 1 — Docker (komplit, modul 12)

Seluruh sistem (PostgreSQL, Redis, API, worker) dalam satu perintah:

```bash
# sekali: salin .env.example menjadi .env, isi DB_PASSWORD & JWT_SECRET
docker compose up -d --build
curl http://localhost:8081/api/v1/health
```

- Seed akun loadtest (mhs01..mhs50 dkk.) berasal dari
  `migrations/docker/011_seed_mhs.sql`, dijalankan otomatis **hanya saat
  volume pgdata masih kosong**. Akun & password: lihat komentar file itu.
- Mengisi ulang state swap (setara swap_reset.sql): `docker compose down -v`
  lalu `docker compose up -d` — seed dieksekusi ulang.
- Reset hanya enrollments mhs (setara reset.sql) tanpa membuang data lain:
  `docker compose exec -T postgres psql -U postgres -d praktikum_backend -c "DELETE FROM enrollments WHERE user_id IN (SELECT id FROM users WHERE username LIKE 'mhs%'); UPDATE courses c SET enrolled_count=(SELECT COUNT(*) FROM enrollments e WHERE e.course_id=c.id);"`

> Peringatan: `down -v` menghapus SELURUH isi database & queue (volume
> terhapus). Gunakan hanya bila memang ingin mulai dari kosong.

## Cara 2 — Lokal tanpa Docker

## Prasyarat

1. **Go 1.22+** terpasang dan `go` ada di `PATH`.
   Cek: `go version`
2. **PostgreSQL** berjalan di `localhost:5432` (atau sesuaikan di `.env`).
   Pastikan user dan database sudah ada (lihat langkah 3).
3. **Redis** berjalan di `localhost:6379` (modul 11).
   - Di Windows: `winget install -e --id Memurai.MemuraiDeveloper`
   - Cek: `memurai-cli ping` → `PONG`
   - Matikan: `memurai.exe --service-stop`
   - Nyalakan: `memurai.exe --service-start`
4. Terminal / command prompt di folder proyek ini.

## Langkah 1 — Siapkan `.env`

Salin `.env.example` menjadi `.env`:

```bash
# Windows
copy .env.example .env

# Linux / macOS
cp .env.example .env
```

Edit file `.env` sesuai lingkunganmu. Minimal yang wajib diubah:

| Key | Contoh | Keterangan |
|---|---|---|
| `DB_HOST` | `localhost` | Host PostgreSQL |
| `DB_PORT` | `5432` | Port PostgreSQL |
| `DB_USER` | `postgres` | User DB |
| `DB_PASSWORD` | `rahasiamu` | Password DB |
| `DB_NAME` | `praktikum_backend` | Nama database |
| `JWT_SECRET` | `openssl rand -hex 32` | **Wajib 32+ karakter acak** |

### Membuat secret JWT

```bash
# Linux / macOS
openssl rand -hex 32

# Windows (PowerShell)
[guid]::NewGuid().ToString("N") + [guid]::NewGuid().ToString("N")
# atau
-join ((1..64) | % { Get-Random -Count 1 -Minimum 0 -Maximum 16 })
```

Copy hasilnya ke `JWT_SECRET` di `.env`.

## Langkah 2 — Buat Database & Tjalankan Migrations

Buka psql atau tools favoritmu.

```bash
psql -U postgres
```

```sql
CREATE DATABASE praktikum_backend;
\c praktikum_backend
```

Jalankan migrations secara berurutan (urutan penting):

```sql
\i migrations/001_create_students.sql
\i migrations/002_auth.sql
\i migrations/003_role_check.sql
\i migrations/004_cursor_index.sql
\i migrations/005_students_cursor_index.sql
\i migrations/006_courses.sql
\i migrations/007_supervisors.sql
\i migrations/008_outbox.sql
\i migrations/009_notifications_user_unique.sql
```

Atau dalam satu perintah:

```bash
psql -U postgres -d praktikum_backend \
  -f migrations/001_create_students.sql \
  -f migrations/002_auth.sql \
  -f migrations/003_role_check.sql \
  -f migrations/004_cursor_index.sql \
  -f migrations/005_students_cursor_index.sql \
  -f migrations/006_courses.sql \
  -f migrations/007_supervisors.sql \
  -f migrations/008_outbox.sql \
  -f migrations/009_notifications_user_unique.sql
```

> Untuk reset dari awal, jalankan `migrations/reset.sql` **DULU**
> (menghapus semua tabel), lalu ulang dari 001.
> Peringatan: `reset.sql` menghapus semua data — tidak bisa dikembalikan.

## Langkah 3 — Jalankan Server

Ada 3 role proses (modul 11):

```bash
go run . -role=api      # hanya HTTP server
go run . -role=worker   # hanya relay outbox + worker asynq
go run . -role=all      # keduanya (default bila flag tidak diberikan)
```

Server API berjalan di port `APP_PORT` (default **8081**).
Kamu akan melihat:

```
INFO server berjalan port=8081
```

Untuk uji modul 11, buka **2 terminal**:
- Terminal 1: `go run . -role=api`
- Terminal 2: `go run . -role=worker`

Relay outbox berjalan di worker dengan interval 1 detik. Worker asynq
mengambil task dari Redis dan mengirim email (log ke `logs/mail.log`).

## Langkah 4 — Uji Endpoint

Buka terminal kedua atau gunakan browser / curl.

### Health check

```bash
curl http://localhost:8081/api/v1/health
```

Harapannya:

```json
{"success":true,"message":"server dan database berjalan"}
```

### Register akun

```bash
curl -X POST http://localhost:8081/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"budi","email":"budi@mail.com","password":"S3cur3P4ss!"}'
```

> Rate limit register: **3/menit per IP**. Kalau kena 429, tunggu 1 menit.

### Login

```bash
curl -X POST http://localhost:8081/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"budi","password":"S3cur3P4ss!"}'
```

Respons:

```json
{
  "success":true,
  "message":"login berhasil",
  "data":{
    "access_token":"eyJhbGciOi...",
    "refresh_token":"a3f2...",
    "token_type":"Bearer",
    "expires_in":900
  }
}
```

> Rate limit login: **5/menit per IP**.

### Pakai access token

```bash
export TOKEN="eyJhbGciOi..."   # hasil login di atas

curl http://localhost:8081/api/v1/auth/me \
  -H "Authorization: Bearer $TOKEN"
```

### Refresh token

```bash
curl -X POST http://localhost:8081/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token":"a3f2..."}'
```

> Token lama langsung dicabut (rotasi). Pemakaian ulang token lama → 401.

### Test rate limiting (login)

```bash
# 6 request login beruntian dalam 1 menit
for i in $(seq 1 6); do
  curl -s -o /dev/null -w "%{http_code}\n" -X POST \
    http://localhost:8081/api/v1/auth/login \
    -H "Content-Type: application/json" \
    -d '{"username":"budi","password":"S3cur3P4ss!"}'
done
```

Output: 4 baris `401` (password salah tapi limit belum tercapai)
lalu 1–2 baris `429` (rate limit tercapai). Header respons 429
mengandung `Retry-After: 60`.

## Menghentikan Server

Tekan **Ctrl+C** di terminal tempat `go run main.go` berjalan.
Server akan menutup koneksi database dengan rapi (graceful shutdown).

## Tools Tambahan

| Tool | Fungsi | Cara pakai |
|---|---|---|
| `tools/mktoken` | Buat access token tanpa login | `go run tools/mktoken/main.go` |
| `tools/tokgen` | Buat token + refresh untuk testing | `go run tools/tokgen/main.go` |
| `tools/dbq` | Query DB manual | `go run tools/dbq/main.go` |
| `tools/loadtest` | Load test endpoint | `go run tools/loadtest/main.go` |
| `tools/redeliver` | Enqueue ulang N salinan task untuk uji idempotency (C.5) | `go run tools/redeliver/main.go -outbox <id> -copies 5` |

## Peringatan

- File `.env` **jangan** di-commit ke git.
- `migrations/reset.sql` menghapus semua data.
- `api-students.exe` di root adalah binary build lama — hapus jika tidak
  diperlukan.

## Modul 11 — Background Jobs

Variabel `.env` tambahan (modul 11):

| Key | Default | Keterangan |
|---|---|---|
| `REDIS_ADDR` | `localhost:6379` | Address Redis |
| `REDIS_PASSWORD` | *(kosong)* | Password Redis (kosong = tanpa auth) |
| `REDIS_DB` | `0` | Nomor DB Redis |
| `WORKER_CONCURRENCY` | `5` | Jumlah task yang diproses paralel |
| `MAILER_DELAY_MS` | `1500` | Delay fake untuk uji graceful shutdown (C.6: `5000`) |
| `MAILER_FAIL_EVERY` | `0` | Setiap N pengiriman gagal sementara (C.3: `3`, C.4: `0`) |

Endpoint tambahan (modul 11, butuh token admin):

| Method | Path | Deskripsi |
|---|---|---|
| GET | /api/v1/admin/queue | Status outbox + queue Asynq (`pending`, `active`, `scheduled`, `retry`, `archived`, `completed`, `processed_today`, `failed_today`) |
| GET | /api/v1/notifications/mine | Notifikasi milik user peminjam (urut `outbox_id DESC`) |

## Audit Log (Modul 10.4)

Setiap event keamanan (401, 403, 413, 429, 5xx) dicatat otomatis ke
`logs/audit.log` dalam format JSON terstruktur.

```bash
# Lihat 20 event terakhir
tail -20 logs/audit.log

# Cari event rate limit
grep "rate_limit" logs/audit.log

# Cari event akses ditolak
grep "access_denied" logs/audit.log
```

Contoh baris:

```json
{"time":"2026-12-03T10:23:45Z","level":"WARN","msg":"audit_event",
 "request_id":"abc-123","event_type":"rate_limit_triggered",
 "ip":"127.0.0.1","method":"POST","path":"/api/v1/auth/login",
 "status_code":429}
```
