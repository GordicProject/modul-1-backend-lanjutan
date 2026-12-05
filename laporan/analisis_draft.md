# D.4 — Draf Poin Analisis (Modul 12)

> **DRAFT POIN — mahasiswa menulis ulang dengan kata-katanya sendiri.**
> Soal D.4 meminta "dengan kata-kata Anda sendiri"; dokumen ini hanya
> poin pemandu, bukan jawaban final. Jangan menyalin apa adanya ke
> `Tugas12_NIM.pdf`.

## 1. Coverage vs mutation testing

- Coverage (baris yang **dijalankan**) ≠ verifikasi (baris yang
  **dicek** teliti). `TestWithinCreditLimit` bisa 100% coverage
  tetap membiarkan `<=`→`<` lolos karena tidak ada skenario tepat
  di batas 24 SKS.
- Mutation testing menangkap itu: ubah operator di production,
  jalankan test — kalau test tetap hijau, berarti test tidak
  benar-benar memeriksa hasil.
- Tapi mutation TIDAK menggantikan coverage: mutation hanya
  menguji bagian yang dimutasi; code yang sama sekali tak
  terjamah test tetap tak terjamah. Coverage murah untuk
  di-jalankan menyeluruh; mutation mahal (tiap mutan = 1 run
  test suite penuh).
- Keduanya saling melengkapi: coverage tunjukkan "yang belum
  dijamah test", mutation tunjukkan "yang dijamah test tapi
  tidak diperiksa".

## 2. Perilaku database yang tidak ditiru fake

Pilih SATU dan jelaskan test-nya:

- **Unique index ditegakkan atomik di server.**
  `notifications_outbox_user_unique` (outbox_id, user_id) di
  Postgres menolak INSERT duplikat di level storage, bahkan
  dengan dua process berbeda. Fake di Go hanya `map` di satu
  process — tidak bisa race antar-process, dan tidak ada
  retry-queue / serialization. Test yang seharusnya:
  **integration test** dengan `TestClaim_OnlyOnce` (Postgres
  nyata) + `TestEnrollEndpoint_ConcurrentCreditLimit` (10
  goroutine, `MaxConns=20`).
- **Validasi ObjectID / tipe.** Postgres menolak cast string
  tak valid ke `int`/`uuid`; fake tidak.
- **Urutan & cursor `_id`.** `ORDER BY created_at, id` di
  Postgres deterministik; fake `newFakeCourseRepo` tidak
  menjamin.
- **Error jaringan / timeout.** `context.WithTimeout` di
  `TestMain` (30 detik) memotong koneksi lambat; fake tidak
  pernah timeout.
- **Jenis test yang seharusnya memeriksa:** integration test
  terhadap database sungguhan (di repo ini: Postgres, bukan
  MongoDB — repo tidak memuat modul review yang memakai Mongo).

## 3. Migration oleh image postgres vs migration di aplikasi

- **initdb (volume kosong, `migrations/docker/`):**
  - Sederhana: tak ada kode migrasi di app.
  - TIDAK jalan bila volume sudah terisi (hanya saat first-boot).
  - Migration baru = manual (exec psql / down -v).
  - Tak ada tracking versi.
- **Migration di app (`TestMain` `tests/integration/main_test.go`):**
  - Skema selalu mutakhir, jalan otomatis tiap test.
  - **Tiga replika** → balapan: beberapa instans menjalankan
    DDL bersamaan. Lock / urutan start jadi masalah. App
    butuh hak DDL.
  - Mitigasi: advisory lock, job migrasi tunggal, tool migrasi
    dengan tabel versi + idempotensi (`IF NOT EXISTS`,
    `ON CONFLICT`). Commit `e0ad5e1` membuat migration 003
    & 009 idempotent (`DO $$ ... IF NOT EXISTS ...`) agar
    `TestMain` bisa dijalankan ulang.

## 4. `SWAGGER_ENABLED=true` + port 8080 terbuka ke internet

Dua risiko konkret:

- **(a) Swagger UI membocorkan peta endpoint, parameter,
  kode error.** Penyerang bisa mengenali target (endpoint
  apa, method apa, error code apa). Perbaikan:
  `SWAGGER_ENABLED=false` di server publik, atau batasi akses
  (auth, IP allowlist, reverse proxy).
- **(b) API terekspos tanpa TLS dan tanpa pembatasan.**
  Credential / token terkirim plaintext; brute-force / DoS
  lebih mudah. Perbaikan: reverse proxy dengan HTTPS,
  rate limiting, firewall hanya port yang perlu.
- Opsional: `ALLOWED_ORIGINS`, secret kuat di `.env`.
