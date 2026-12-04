# CHANGELOG_FIXES.md

Daftar perbaikan yang sudah VERIFIKASI (berlaku global sesuai aturan
`CLAUDE.md`: entri baru di ATAS, entri lama di bawah; `PENDING
verifikasi` untuk yang belum terbukti di prod/registry).

Konvensi:
- Nomor `Fix #N` — bentrok antar-sesi diselesaikan dengan sufiks huruf
  (mis. `#38b`), tidak dengan menggeser nomor lama.
- Entri ditulis HANYA setelah fix terverifikasi.
- Angka nyata (jumlah error, durasi, hasil repro sebelum-sesudah).
- Kolom "Verifikasi" merujuk output uji (C.1–C.7, D.2, D.3); file teks
  buktinya tersimpan di mesin lokal (folder `bukti/`), tidak ikut di repo.

---

## Modul 11 — Background Jobs & Asynchronous Processing

### Fix #11 — `notifications.sent_at` NOT NULL membuat claim auto-stamp, retry ter-skip selamanya

| Field | Isi |
|---|---|
| Tanggal | 2026-12-04 |
| File | `migrations/010_notifications_sent_at_nullable.sql` (baru), `app/repository/notification_repository.go` (`Claim` + `MarkSent` + `MaxOutboxID`), `app/service/notification_worker.go` → `HandleSend` (akir `WithTxOnce`), `app/model/notification.go` (`Notification.SentAt *time.Time`) |
| Masalah | Setelah Fix #9 (claim di dalam `WithTxOnce`), `sent_at` masih NOT NULL DEFAULT now(). `Claim` INSERT auto-stamp `sent_at = now()` bahkan saat `mailer.Send` gagal di tengah transaction. Saat task retry, `MaxOutboxID` (cek-usang D.4.4 Opsi B) melihat `sent_at IS NOT NULL` pada baris yang belum terkirim dan mengira event sudah dikirim → skip sebagai usang → email hilang selamanya. |
| Akar | Skema lama menganggap `sent_at` terisi = "sudah dikirim". Dengan `DEFAULT now()`, baris claim yang email-nya gagal pun ikut ter-stamp → skema dan semantics tidak selaras. Fix #9 memindah claim ke `WithTxOnce` tapi tidak mengubah skema, jadi bug muncul. |
| Fix | 1) Migration 010: `sent_at DROP NOT NULL` + `DROP DEFAULT`. 2) `Claim` kini INSERT `sent_at = NULL` eksplisit. 3) `MarkSent(outboxID, userID)` — `UPDATE ... SET sent_at = now() WHERE sent_at IS NULL` — dipanggil setelah `mailer.Send` sukses, masih di dalam `WithTxOnce`. 4) `MaxOutboxID` kini `WHERE sent_at IS NOT NULL` — hanya baris SUDAH TERKIRIM dianggap "terbaru"; baris pending (claim tercatat, belum terkirim) tidak mengunci retry. 5) `model.Notification.SentAt` → `*time.Time` (NULL = belum terkirim). |
| Verifikasi | ✅ `go build ./...` & `go vet ./...` bersih. C.3 (`bukti/c3-temporary-failure.txt`): 5 baris notifications, semua `sent_at IS NOT NULL` setelah retry sukses; sebelum fix, claim auto-stamp membuat `sent_at` terisi walau email gagal. C.5 (`bukti/c5-idempotency.txt`): redeliver tidak menghasilkan duplikat. |
| Pelajaran | Semantik kolom: bila `sent_at` = "sudah terkirim", maka `NOT NULL DEFAULT now()` adalah kontrak yang salah untuk claim-pending. Column harus NULL sampai aksi nyata terjadi. `MaxOutboxID` harus selaras dengan skema: hanya baris terkirim yang boleh mengunci stale guard. |
| Log Keyword | `sent_at`, `MarkSent`, `sent_at IS NOT NULL`, `sent_at nullable`, `C.3`, `010_` |
| Deploy | ✅ LIVE 2026-12-04 (uji C.3 + C.5 LOLOS) |

### Fix #10 — Relay outbox tidak di-wire ke proses worker

| Field | Isi |
|---|---|
| Tanggal | 2026-12-03 |
| File | `worker.go` → `startWorker`, `config/relay.go` (baru), `app/service/notification_worker.go` → `NewNotificationWorker`, `.env.example` |
| Masalah | `OutboxRelay` (yang mem-publish event dari tabel outbox ke Redis) tidak pernah dijalankan di runtime — tidak ada `go relay.Run(ctx)` di `startWorker`. Dampak: `outbox` menumpuk, `queue.pending` = 0, tidak ada notifikasi sama sekali. |
| Akar | Sesi sesi lalu mengerjakan `OutboxRelay` sebagai komponen lengkap, tapi melupakan wiring-nya di `worker.go`. `NewOutboxRelay` di `config/relay.go` tidak ada (belum dibuat), jadi `worker.go` memanggil `service.NewOutboxRelay` langsung — interval & batch dari `.env` tidak terbaca di satu tempat. |
| Fix | 1) Buat `config/relay.go`: `RelayInterval()` + `RelayBatchSize()` (baca `RELAY_INTERVAL_SECONDS`, `RELAY_BATCH_SIZE` dari `.env`), dan wrapper `config.NewOutboxRelay(logger, outbox, tx, client)`. 2) `worker.go` ganti `service.NewOutboxRelay(...)` → `config.NewOutboxRelay(logger, outboxRepository, txManager, client)`. 3) `NewNotificationWorker` kini menerima `TaskEnqueuer` (client Asynq) supaya relay bisa enqueue task melalui interface yang sama — tidak perlu client kedua. |
| Verifikasi | ✅ `go build ./...` bersih. Runtime: C.1–C.7 + D.1–D.3 semua LOLOS — relay mengambil event outbox setiap 1 dtk, `relay_done` / `relay_delayed` muncul di log sesuai kondisi Redis |
| Pelajaran | Komponen yang sudah jadi (relay) tetap tak berguna tanpa wiring di entry point. Setiap kali menambah komponen, cek: "di mana saya memanggilnya?" `NewOutboxRelay` di `config/` bukan di `worker.go` supaya `.env` terbaca di satu tempat (layer Frameworks & Drivers, bukan business logic). |
| Log Keyword | `relay`, `go relay.Run`, `config/relay.go`, `RELAY_INTERVAL_SECONDS`, `RELAY_BATCH_SIZE` |
| Deploy | ✅ LIVE 2026-12-04 (uji C.1–C.7 + D.1–D.3 LOLOS) |

### Fix #9 — Claim di luar transaction (pool) membuat commit sendiri

| Field | Isi |
|---|---|
| Tanggal | 2026-12-03 |
| File | `app/service/notification_worker.go` → `HandleSend` |
| Masalah | `notifications` = 6 tetapi `mail.log` < 6; `already_sent: true` berulang di log |
| Akar | `w.notifications.Claim(...)` dipanggil di luar `WithTxOnce` (pool). `Claim` memakai `ON CONFLICT DO NOTHING` + `RETURNING id` di connection pool, jadi commit sendiri. Bila email gagal, claim sudah tercatat → attempt berikutnya tidak kirim lagi walau email tidak dikirim. |
| Fix | `w.notifications.WithTx(tx).Claim(...)` — claim dan `mailer.Send` di dalam SATU `WithTxOnce`: kirim gagal → claim ikut rollback; kirim sukses → claim commit |
| Verifikasi | ✅ C.5 (`bukti/c5-idempotency.txt`): redeliver 5× dengan `tools/redeliver` → `notifications` = 1 baris, `mail.log` = 1 baris; tidak ada `already_sent: true` berulang |
| Pelajaran | `ON CONFLICT DO NOTHING` di pool = write standalone. Setiap statement yang harus atomik dengan aksi lainnya (email) harus di `WithTxOnce`. |
| Log Keyword | `already_sent`, `WithTxOnce`, `Claim`, `notifications` vs `mail.log`, `C.5` |
| Deploy | ✅ LIVE 2026-12-04 (uji C.5 LOLOS) |

### Fix #8 — `SkipRetry` terbungkus teks, tidak errors.Is

| Field | Isi |
|---|---|
| Tanggal | 2026-12-03 |
| File | `app/service/notification_worker.go` → `HandleSend` (akir `HandleSend`, case `ErrPermanentDelivery`) |
| Masalah | Task `salahalamat` (email tidak valid / SMTP 4xx) di-retry 6×, bukan langsung archived |
| Akar | `fmt.Errorf("%v: %w", asynq.SkipRetry, err)` — SkipRetry masuk sebagai TEKS di depan, bukan wrapper; `errors.Is(err, asynq.SkipRetry)` = `false` → Asynq tidak mengenali permanent failure |
| Fix | `fmt.Errorf("%w: %v", asynq.SkipRetry, err)` — `%w` di depan, SkipRetry jadi root cause yang bisa di `errors.Is` |
| Verifikasi | ✅ C.4 (`bukti/c4-permanent-failure.txt`) + D.2 (`bukti/d2-quota-fanout.txt`): task `salahalamat` langsung archived setelah 1×, `queue.failed_today`=1, `queue.archived`=1; D.2: 1 PATCH kuota → 4 outbox fan-out, user salahalamat gagal permanen |
| Pelajaran | `errors.Is` mencari root-cause chain; urutan format string menentukan siapa wrapper-nya. `fmt.Errorf("%v: %w", x, y)` = `x` jadi teks, `y` jadi root. `fmt.Errorf("%w: %v", x, y)` = `x` jadi root. |
| Log Keyword | `SkipRetry`, `salahalamat`, `archived`, `queue.failed`, `C.4`, `D.2` |
| Deploy | ✅ LIVE 2026-12-04 (uji C.4 + D.2 LOLOS) |

### Fix #7 — Relay menandai `published_at` walau enqueue gagal

| Field | Isi |
|---|---|
| Tanggal | 2026-12-03 |
| File | `app/service/outbox_relay.go` → `RelayOnce` |
| Masalah | Redis mati: `outbox_pending` bukan 3 (mis. 2); event hilang — sudah `published_at` tapi tidak ada task di Redis, dan relay tidak ambil lagi |
| Akar | `ids = append(ids, e.ID)` dijalankan SEBELUM `r.publish(ctx, e)`; bila publish gagal, id masih masuk `ids` → `MarkPublished(ids)` ikut menandai event gagal |
| Fix | `append` dipindahkan ke SETELAH `r.publish` sukses; event gagal tidak masuk `ids`, `published_at` tetap NULL, relay akan ambil lagi pada putaran berikutnya |
| Verifikasi | ✅ C.2 (`bukti/c2-redis-mati.txt`) + D.3 (`bukti/d3-percobaan-pembanding.txt`): bug = outbox 65,66 marked `di_publish=t` walau enqueue gagal, 2 dari 3 event hilang; fix = outbox 68,69 tetap `di_publish=f`, 2 dari 2 terkirim setelah Redis restart |
| Pelajaran | Saat enqueue batch, "gagal di tengah" harus tidak menandai seluruh batch. Urutan `append` dan `MarkPublished` adalah bagian dari atomicity. |
| Log Keyword | `outbox_pending`, `published_at`, `relay_delayed`, `relay_done`, `C.2`, `D.3` |
| Deploy | ✅ LIVE 2026-12-04 (uji C.2 + D.3 LOLOS) |

### Fix #6 — `Drop` memakai konstanta event salah

| Field | Isi |
|---|---|
| Tanggal | 2026-12-03 |
| File | `app/service/course_service.go` → `Drop` |
| Masalah | Event ke-2 di `outbox` bertipe `enrollment.created` (bukan `.dropped`); worker mengirim email "berhasil terdaftar" padahal mahasiswa keluar |
| Akar | Typo konstanta: `model.EventEnrollmentCreated` alih-alih `model.EventEnrollmentDropped` |
| Fix | `model.EventEnrollmentDropped` |
| Verifikasi | ✅ C.1 (`bukti/c1-jalur-normal.txt`): outbox mhsuji 4 baris urut `created/dropped/created/swapped`; subjek notifications sesuai; `mail.log` 4 baris |
| Pelajaran | Konstanta event harus dipakai; kalau konstanta tak ada di compile-time, typo lolos sampai runtime. Uji C.1 mengungkap bug ini. |
| Log Keyword | `enrollment.created`, `enrollment.dropped`, `Drop`, `C.1` |
| Deploy | ✅ LIVE 2026-12-04 (uji C.1 LOLOS) |

### Fix #5 — `s.outbox.Insert` di luar transaction

| Field | Isi |
|---|---|
| Tanggal | 2026-12-03 |
| File | `app/service/course_service.go` → `Enroll` langkah 4 (dan `Drop`, `Swap`) |
| Masalah | `outbox` mhsuji punya baris ekstra, nomor id terlewat; event tercatat walau transaksi KRS di-rollback (mis. `ALREADY_ENROLLED` tetap menyisakan 1 baris outbox yatim) |
| Akar | `s.outbox.Insert(...)` memakai pool (repository asal, di luar tx) — commit sendiri walau tx KRS gagal. `LockStudent` tidak berlaku ke outbox, jadi 2 request serentak bisa mencatat 2 event untuk pendaftaran yang sama |
| Fix | `s.outbox.WithTx(tx).Insert(...)` — Insert ikut tx; bila langkah 5 (InsertEnrollment) gagal, catatan outbox ikut rollback |
| Verifikasi | ✅ C.1 (`bukti/c1-jalur-normal.txt`): outbox mhsuji TEPAT 4 baris (created/dropped/created/swapped), nomor berurutan, tanpa yatim |
| Pelajaran | Setiap statement yang harus atomik dengan perubahan data WAJIB lewat `WithTx(tx)`. Repository yang di-bind pool (hasil `NewXxxRepository(pool)`) tidak akan ikut rollback. |
| Log Keyword | `outbox yatim`, `WithTx`, `409 ALREADY_ENROLLED`, `C.1` |
| Deploy | ✅ LIVE 2026-12-04 (uji C.1 LOLOS) |

### Fix #4 — Kunci map `Queues` salah (nama task, bukan nama queue)

| Field | Isi |
|---|---|
| Tanggal | 2026-12-03 |
| File | `config/queue.go` → `NewWorkerServer` |
| Masalah | `outbox.published_at` terisi tetapi notifikasi tidak muncul; `queue.pending` terus menumpuk; worker tidak mengambil task apa-apa |
| Akar | `Queues: map[string]int{model.TaskSendNotification: 1}` — Asynq menginterpretasi kunci map sebagai NAMA QUEUE ("notification:send"), bukan NAMA JENIS TASK. Task relay masuk ke queue `model.QueueNotifications` ("notifications") — tidak ada worker yang mendengarkan → task numpuk |
| Fix | `Queues: map[string]int{model.QueueNotifications: 1}` — kunci = nama queue, sama dengan `asynq.Queue(model.QueueNotifications)` di relay |
| Verifikasi | ✅ C.1 (`bukti/c1-jalur-normal.txt`): `/admin/queue` → `outbox_pending=0`, `queue.pending=0`, `queue.completed=4` |
| Pelajaran | Asynq: `Queues` (kunci) = nama QUEUE; `Task.Type` (kunci `ServeMux`) = JENIS TASK. Dua dimensi berbeda yang mudah tertukar. |
| Log Keyword | `queue.pending`, `outbox_pending`, `notifications`, `C.1` |
| Deploy | ✅ LIVE 2026-12-04 (uji C.1 LOLOS) |

### Fix #3 — Signature handler `HandleSend` tidak cocok `asynq.HandleFunc`

| Field | Isi |
|---|---|
| Tanggal | 2026-12-03 |
| File | `app/service/notification_worker.go` → `HandleSend` |
| Masalah | `go build` gagal: `cannot use worker.HandleSend as func(context.Context, *asynq.Task)` — handler di-mux harus pointer |
| Akar | `t asynq.Task` (nilai) di signature; Asynq butuh pointer karena handler perlu membaca payload yang bisa dimodifikasi library |
| Fix | `t *asynq.Task` |
| Verifikasi | Compiler: `go build ./...` lolos setelah fix |
| Pelajaran | Kontrak `asynq.HandlerFunc` = `func(context.Context, *asynq.Task) error` — pointer, bukan nilai. |
| Log Keyword | `HandleSend`, `asynq.HandleFunc`, `compiler` |
| Deploy | ✅ LIVE 2026-12-03 (compiler) |

### Fix #2 — `asynq.NewTask` menerima `[]byte`, bukan struct

| Field | Isi |
|---|---|
| Tanggal | 2026-12-03 |
| File | `app/service/outbox_relay.go` → `publish` |
| Masalah | `go build` gagal: `cannot use job (model.NotificationJob) as []byte in argument to asynq.NewTask` |
| Akar | Payload Asynq adalah `[]byte`; struct harus di-marshal dulu |
| Fix | `payload, _ := json.Marshal(job)` lalu `asynq.NewTask(type, payload, ...)` |
| Verifikasi | Compiler: `go build ./...` lolos setelah fix |
| Pelajaran | Asynq payload = `[]byte`. JSON-marshal selalu; jangan langsung struct. |
| Log Keyword | `NewTask`, `json.Marshal`, `compiler` |
| Deploy | ✅ LIVE 2026-12-03 (compiler) |

### Fix #1 — `LogMailer` (nilai) tidak mengimplement `Mailer`

| Field | Isi |
|---|---|
| Tanggal | 2026-12-03 |
| File | `helper/mailer.go` → `NewLogMailer` |
| Masalah | `go build` gagal: `LogMailer does not implement Mailer (missing Send)` — method `Send` pointer receiver |
| Akar | `return LogMailer{...}, nil` (nilai, bukan pointer) — mutex & atomic disalin per panggil; method pointer-receiver tak terlihat dari nilai |
| Fix | `return &LogMailer{...}, nil` — pointer |
| Verifikasi | Compiler: `go build ./...` lolos setelah fix |
| Pelajaran | Method pointer-receiver tidak terlihat dari nilai. `NewXxx` yang mengembalikan `Mailer` (interface) WAJIB `&Xxx{...}`. |
| Log Keyword | `LogMailer`, `Mailer`, `pointer receiver`, `compiler` |
| Deploy | ✅ LIVE 2026-12-03 (compiler) |

### Catatan (bukan fix)

- **Query monitoring `di-publish`**: alias SQL dengan tanda hubung di modul
  bikin SQL error/ambigu. Alias valid: `di_publish` (atau kutip `"di-publish"`).
  Sudah di `11.md` bagian "Catatan tambahan". Bukan bug kode.
