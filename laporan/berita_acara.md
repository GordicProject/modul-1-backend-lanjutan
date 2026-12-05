# D.1 — Berita Acara Perbaikan (Modul 12)

Delapan dari sembilan kesalahan runbook terbukti dengan keluaran nyata.
Kesalahan #9 (runbook: "belum ditemukan") di repo ini ternyata terbukti
sebagai `TxManager maxAttempts=0`; baris ke-9 di bawah diisi dengan
bukti nyata, bukan placeholder. Setiap baris merujuk commit
SHAs di branch `modul12-testing-swagger-docker`.

Bukti mentah tersimpan di `evidence/`; file teks buktinya tidak ikut
di-commit (gitignored).

## Tabel 9 baris

| No | Lokasi (file, fungsi) | Gejala yang diamati | Pemeriksaan yang mengungkap | Akar masalah | Perbaikan (commit) |
|---|---|---|---|---|---|
| 1 | `app/service/notification_rules_test.go`, `TestBuildQuotaMessage` | T1_before: `notification_rules_test.go:54:1: wrong signature for TestBuildQuotaMessage, must be: func TestBuildQuotaMessage(t *testing.T)` diikuti `FAIL api-students/app/service [setup failed]` | T1 (compiler) | Signature memakai nilai `testing.T`, bukan pointer `*testing.T`; `go test` hanya mengenali `func TestXxx(t *testing.T)` | `t *testing.T` (commit `e0c80c7`) |
| 2 | `app/service/course_errors_test.go`, `TestTranslateCourseError` | Compile error: `service.translateCourseError` tak di-export dan file memakai `package service_test` sehingga fungsi tak terlihat | T1 (compiler) | File di-declare `service_test` (black-box) padahal memanggil fungsi private `translateCourseError` (white-box); juga mencegah import cycle | Ubah ke `package service`; hapus import `api-students/app/service`; panggil `translateCourseError(tt.err)` tanpa prefix (commit `e0c80c7`) |
| 3 | `app/service/notification_worker_test.go`, `TestHandleSend_PermanentFailures` | T1_after masih merah: test membandingkan `err != asynq.SkipRetry`, padahal Asynq memeriksa dengan `errors.Is` — test diam-diam hijau bila worker membungkus `SkipRetry`, dan merah bila worker mengembalikan `SkipRetry` langsung | T1 + baca production | Perbandingan `!=` bertentangan dengan pola `errors.Is` yang dipakai Asynq; wrapper error (mis. `fmt.Errorf("...: %w", asynq.SkipRetry)`) tidak terdeteksi `!=` | Ganti menjadi `!errors.Is(err, asynq.SkipRetry)` + tambahkan import `"errors"` (commit `326118d`) |
| 4 | `tests/integration/main_test.go`, `TestMain` | T4_before: `TEST_DATABASE_URL tidak diisi: integration test dilewati` lalu `ok` — padahal `TEST_DATABASE_URL` sebenarnya diisi | T4 + `-v` (hitung `--- PASS` = 0) | Arah kondisi terbalik: `if dsn != ""` seharusnya `if dsn == ""` | Balik menjadi `if dsn == ""` (commit `21236be`) |
| 5 | `tests/integration/main_test.go`, `seedCourse` | T4 merah: kelas seed sudah terhapus saat dipakai (FK / `ErrNotFound`) | T4 + baca kode | `defer func(){...}()` di `seedCourse` menjalankan pembersihan saat fungsi KEMBALI, bukan setelah test selesai; komentar di `seedStudent` menyebut `t.Cleanup` | Ganti `defer func(){...}()` menjadi `t.Cleanup(func(){...})` (commit `21236be`) |
| 6 | `tests/integration/main_test.go`, `TestMain` | T6 mutation: hapus `FOR UPDATE` di `LockStudent` lalu `go test -tags=integration -count=3 -run Concurrent ./tests/integration/` — `TestEnrollEndpoint_ConcurrentCreditLimit` TETAP hijau (semua request antre di 1 koneksi) | mutation T6 (bukti `evidence/T6_mutation.txt`) | `cfg.MaxConns = 1` membuat semua request konkuren antre di satu koneksi sehingga tidak pernah benar-benar serentak; mutation `FOR UPDATE` tidak terdeteksi | `cfg.MaxConns = 20` (≥ jumlah `attempts`=10) (commit `21236be`) |
| 7 | `app/service/course_service_test.go`, `newTestEnv` | T2 (`-shuffle=on -count=5`) merah: state kelas bocor antar-test (mis. `TestEnrollEndpoint_...` melihat kelas dari test lain; komentar menyatakan tiap test dapat fake baru) | T2 (`-shuffle=on -count=5` × 3) | Variabel `sharedCourses` global dipakai semua test; hilangkan global dan buat fake baru di tiap `newTestEnv` | Hapus `sharedCourses`; di `newTestEnv`: `courses := newFakeCourseRepo(...)` (commit `e2cc7ff`) |
| 8 | `app/service/course_rules_test.go`, `TestWithinCreditLimit` | T5 mutation SEBELUM perbaikan: ganti `<=` menjadi `<` di `WithinCreditLimit` — test TETAP hijau (tidak ada skenario tepat di batas 24 SKS); SETELAH menambah baris batas, mutation sama sekarang FAIL di `tepat_di_batas_24` | mutation T5 (bukti `evidence/T5_mutation.txt`) | Tabel test tidak punya skenario `taken: 21, adding: 3` (tepat di batas 24 SKS); mutation `<=`→`<` lolos tanpa terdeteksi | Tambah baris `{name: "tepat di batas 24", taken: 21, adding: 3, want: true}` (commit `e2cc7ff`) |
| 9 | `app/repository/tx.go` + `app/service/course_service_test.go` + `app/service/fakes_test.go` | T1 merah: test unit `TestEnrollEndpoint_...` (di `course_service_test.go`) memuat `&repository.TxManager{}` kosong → `WithTx` memanggil `m.pool.Begin` pada `pool == nil` → panic; juga `LockStudent`/`LockCourses` tidak di-implement di fake | T1 + baca production (`runOnce` di `tx.go`) | `TxManager` dengan `pool: nil` dan `maxAttempts: 0` membuat `WithTx`/`WithTxOnce` tidak berjalan; fake `fakeCourseRepo` belum meng-implement method `LockStudent`/`LockCourses` yang ditambahkan modul 9 | Tambah `NewTxManagerNoPool()` (kembalikan `TxManager{pool: nil, maxAttempts: 1}`) + type `noOpDBTX` di `tx.go`; `course_service_test.go` memakai `repository.NewTxManagerNoPool()`; `fakes_test.go` menambah `LockStudent`/`LockCourses` no-op (commit `b96da93`) |

## Catatan jujur

- **T3 coverage = 3 fungsi 100%, bukan 4.** Runbook Fase 4 T3
  mengharapkan `WithinCreditLimit`, `CreditsAfterSwap`,
  `NormalizeTags`, `BuildMessage` masing-masing 100%. Repo ini
  TIDAK memuat modul review (file `review_rules_test.go` tidak ada),
  sehingga `NormalizeTags` tidak ada di `app/service/`. Yang 100%
  di `evidence/T3_after.txt`: `WithinCreditLimit`
  (`course_rules.go:9`), `CreditsAfterSwap`
  (`course_rules.go:14`), `BuildMessage`
  (`notification_rules.go:13`). `BuildQuotaMessage`
  (`notification_rules.go:39`) juga 100% (bonus). Total
  statement coverage `app/service` = 12.3%.
- **B2-essential swagger path = 10, bukan 11.** Runbook Fase 6 C.2-2
  mengharapkan 11 path termasuk `/courses/{id}/reviews` (modul
  review). Repo `api-students` tidak memuat modul review, jadi path
  yang ada: `/auth/register`, `/auth/login`, `/auth/refresh`,
  `/courses`, `/courses/mine`, `/courses/{id}`,
  `/courses/{id}/enroll`, `/enrollments/swap`,
  `/notifications/mine`, `/admin/queue` (lihat
  `evidence/C2_2_path_count.txt`). Setelah D.3, `docs/swagger.json`
  memuat 23 path (anotasi 18 endpoint yang belum terdokumentasi,
  commit `eebc915`).
- **Baris ke-9 di-fill dengan bukti nyata.** Runbook 3.2 menyebut
  baris ke-9 "belum ditemukan". Di repo ini, setelah 8 perbaikan
  di atas, `go test ./app/service/` masih merah karena
  `course_service_test.go` memuat `&repository.TxManager{}` kosong.
  Akarnya: `TxManager` tanpa pool membuat `WithTx` tidak berjalan,
  dan `fakeCourseRepo` belum meng-implement `LockStudent` /
  `LockCourses`. Perbaikannya commit `b96da93`
  (`NewTxManagerNoPool` + `noOpDBTX` + 2 fake `Lock*`). Bukti:
  `git show b96da93` (3 file, 33 insertions, 2 deletions).
- **T4 sekarang 6/6, bukan lagi "dilewati".** Sebelum perbaikan #4,
  T4 mencetak `TEST_DATABASE_URL tidak diisi: integration test
  dilewati` lalu `ok`. Setelah perbaikan, T4 menjalankan 6 test
  integration (`TestIncrementEnrolled_StopsAtQuota`,
  `TestInsertEnrollment_Duplicate`, `TestWithTx_RollsBackEveryStep`,
  `TestClaim_OnlyOnce`, `TestEnrollEndpoint_WritesOutboxOnlyOnSuccess`,
  `TestEnrollEndpoint_ConcurrentCreditLimit`) — lihat
  `evidence/T4_after.txt`.
- **Mutation D.2 (swap/drop)** ditangani di commit `76fc29f`
  (`tests/integration/swap_drop_api_test.go` + 2 mutation di
  `evidence/D2_swap_mutation.txt` dan `evidence/D2_drop_mutation.txt`);
  revert-nya di `evidence/D2_mutation_revert.txt` (`git diff
  app/service/course_service.go` kosong, 2/2 PASS lagi).
- **Claim 23505 + migration idempotent** ditangani di commit
  `e0ad5e1` (`app/repository/notification_repository.go`,
  `app/service/notification_worker.go`, `migrations/003_role_check.sql`,
  `migrations/009_notifications_user_unique.sql`). Perubahan ini
  bukan bagian dari 9 kesalahan tertanam, melainkan perbaikan
  produksi agar `TestClaim_OnlyOnce` benar-benar menguji mekanisme
  idempotensi di sisi consumer (Postgres unique constraint 23505),
  bukan `ON CONFLICT DO NOTHING`. Migration 003 dan 009 dibuat
  idempotent (`DO $$ ... IF NOT EXISTS ...`) agar `TestMain` bisa
  dijalankan ulang tanpa error.
- **Semua perbaikan = commit terpisah.** `git log --oneline`
  branch ini: `607c1de` (salin B1) → `7e9c45f` (kerangka) →
  `e0c80c7` (#1, #2) → `326118d` (#3) → `21236be` (#4, #5, #6) →
  `e2cc7ff` (#7, #8) → `b96da93` (#9) → `e0ad5e1` (Claim 23505) →
  `0e254f9` (B2 swagger) → `0cb1979` (Docker) → `76fc29f` (D.2) →
  `eebc915` (D.3) → `2350a02` + `426c4bd` (chore). Setiap baris
  tabel di atas merujuk commit SHA-nya.
