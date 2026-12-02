# Berita Acara — Modul 7 (students project)

Konteks: repo ini adalah proyek **students** (bukan salinan referensi modul
yang memakai `user_service.go`/`user_repository.go`). Kesembilan kesalahan
tertanam Lampiran C modul dirancang untuk file-file referensi itu; tidak
semuanya ada di proyek ini. Yang benar-benar ditemukan di kode proyek ini:
**2 kesalahan perilaku** (bug #7 dan bug #9 modul, dengan penomoran ulang di
bawah). Tiga "kesalahan compile" Lampiran C (`#1`, `#2`, `#3`) **tidak ada**
karena proyek ini tidak memuat file yang memuat bug tersebut; build sejak
awal berjalan tanpa pesan compile.

Kesalahan yang TIDAK DITEMUKAN di proyek ini (dan alasannya) dicatat di
bagian akhir — sesuai aturan modul #10: laporkan apa adanya.

---

### Temuan #1 — strongpassword tag terbalik
- **Berkas & baris:** helper/validator.go:56 (sebelum perbaikan)
- **Jenis:** Lolos compiler tetapi salah perilaku
- **Gejala:** (unit test sebelum perbaikan) register dengan password kuat
  `rahasia123` **ditolak** dengan pesan field `password:""` (string kosong),
  sedangkan password lemah `password123` **lolos** validasi.
- **Akar masalah:** `passwordStrength()` mengembalikan string kosong bila
  KUAT dan berisi pesan bila LEMAH. Tag memakai `passwordStrength(...) !=
  ""` — artinya "kuat ditolak, lemah diterima", terbalik dari niat.
- **Perbaikan:** ganti `!= ""` menjadi `== ""`.
- **Bukti:** `go test ./helper/ -run TestStrongPasswordTag -v` (setelah
  perbaikan) — kuat lolos, lemah ditolak dengan pesan benar. Lihat
  `bukti/bug7-strongpassword.txt`. Rujuk C.8 #3 (pesan tak kosong), #4
  (password kuat diterima).

### Temuan #2 — CSV kosong karena Flush tidak dipanggil
- **Berkas & baris:** helper/negotiate.go (WriteUsersCSV, baris ~66–69)
- **Jenis:** Lolos compiler tetapi salah perilaku
- **Gejala:** `Accept: text/csv` menghasilkan body kosong. `encoding/csv`
  menampung output di buffer internal writer; `buffer.String()` dibaca
  sebelum data dipindahkan, sehingga CSV yang dikirim tak berisi apa pun.
- **Akar masalah:** `csv.Writer` menunda penulisan sampai `Flush()`. Kode
  memanggil `writer.Error()` lalu `buffer.String()` tanpa `Flush()` di
  antaranya — data masih di buffer writer, bukan di buffer tujuan.
- **Perbaikan:** tambah `writer.Flush()` sebelum `writer.Error()`.
- **Bukti:** unit test mereproduksi logika (header + baris + Flush) dan
  memeriksa jumlah baris hasil. Rujuk C.8 #13 (CSV berisi data).

---

## Kesalahan Lampiran C yang TIDAK ditemukan di proyek ini

| # modul | Alasan tidak ada di proyek ini |
|---|---|
| #1 `config/app.go` `appErr.cause.Error()` | `config/app.go:89` sudah memakai `appErr.Error()` (yang memuat code+message+cause). Compiler aman. |
| #2 `PatchUserRequest.Username` bertipe `string` | Proyek ini tidak punya `PatchUserRequest`; PATCH student memakai `PatchStudentRequest` dengan pointer + `omitnil` sejak awal. |
| #3 `middleware/middleware.go` `status` tak terpakai | `middleware.go` sudah memakai `slog.Int("status", status)`; variabel terpakai, build bersih. |
| #4 `config/app.go` kondisi log terbalik | `config/app.go:81` sudah `>= fiber.StatusInternalServerError` → 5xx ERROR. Benar. |
| #5 `translateError` `default: return nil` | Tidak ada `translateError` di proyek ini; kegagalan repository diteruskan via `helper.Internal` di `admin_service.go`. |
| #6 `Validation()` status 400 | `helper/errors.go` sudah memakai `fiber.StatusUnprocessableEntity` (422). Benar. |
| #8 `ORDER BY created_at ASC` | `user_repository.go` `FindAfterCursor` sudah `ORDER BY created_at DESC, id DESC` — sesuai komentar dan index. Benar. |

Catatan: proyek students memakai endpoint `/admin/users/cursor`
(bukan `/users`), dan bug yang "tertanam" dalam modul pada file
`user_service.go`/`user_repository.go` tidak relevan karena file itu
tidak ada di proyek ini — yang ada `admin_service.go` +
`user_repository.go` (yang sudah saya tulis benar di Fase 7).
