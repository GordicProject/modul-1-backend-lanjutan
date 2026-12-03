# Cara Menjalankan — API Praktikum Backend Lanjut (Modul 10)

## Prasyarat

1. **Go 1.22+** terpasang dan `go` ada di `PATH`.
   Cek: `go version`
2. **PostgreSQL** berjalan di `localhost:5432` (atau sesuaikan di `.env`).
   Pastikan user dan database sudah ada (lihat langkah 3).
3. Terminal / command prompt di folder proyek ini.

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
  -f migrations/007_supervisors.sql
```

> Untuk reset dari awal, jalankan `migrations/reset.sql` **DULU**
> (menghapus semua tabel), lalu ulang dari 001.
> Peringatan: `reset.sql` menghapus semua data — tidak bisa dikembalikan.

## Langkah 3 — Jalankan Server

```bash
go run main.go
```

Server berjalan di port yang tercantum di `APP_PORT` (default **8081**).
Kamu akan melihat:

```
INFO server berjalan port=8081
```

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

## Peringatan

- File `.env` **jangan** di-commit ke git.
- `migrations/reset.sql` menghapus semua data.
- `api-students.exe` di root adalah binary build lama — hapus jika tidak
  diperlukan.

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
