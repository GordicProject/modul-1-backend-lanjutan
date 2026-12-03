# Modul 11 — Uji C.1–C.7 & Percobaan Pembanding D.3 (butuh Redis)
Status: DITUNDA · Service: api-students (latihan-fiber) · Diperbarui: 2026-12-03

## Sedang dikerjakan
Tidak ada yang berjalan. Kode sudah diperbaiki & build bersih; blokir murni
lingkungan (Redis + PostgreSQL tidak terpasang di mesin sesi ini).

## Status terakhir (terbukti)
- 10 bug di D.1 + Fix #10 (relay belum diwiring) semuanya sudah diperbaiki;
  `go build ./... && go vet ./...` bersih.
- CHANGELOG_FIXES.md berisi Fix #1–#10 (Fix #1–#3 `✅ LIVE` compiler;
  #4–#10 `PENDING` uji Redis).
- Bukti D.1 lengkap: `bukti/d1/01…09-*` + Fix #10 di `bukti/d1/10-relay-wiring.txt`.
- Dokumen `11.md` (D.1–D.4) sudah ditulis; D.4.4 Opsi B memakai `outbox_id`.
- Relay outbox sekarang diwiring ke `startWorker` (Fix #10):
  `config/relay.go` (env + wrapper), `worker.go` (`go relay.Run(ctx)`),
  `NewNotificationWorker` menerima `TaskEnqueuer`.
- `.env.example` sudah punya `RELAY_INTERVAL_SECONDS` dan `RELAY_BATCH_SIZE`.

## Tidak bisa dikerjakan di sesi ini
`memurai-cli`, `redis-cli`, `psql` TIDAK terpasang. Karena itu
C.1–C.7, D.2 fan-out, dan D.3 pembanding hanya berupa kerangka
berlabel `PENDING` di `bukti/`.

## Langkah berikutnya (di mesin yang ada Redis + PostgreSQL)
1. Pasang Redis (`winget install -e --id Memurai.MemuraiDeveloper`), cek
   `memurai-cli ping` → `PONG`.
2. Jalankan migrasi `008_outbox.sql` dan `009_notifications_user_unique.sql`.
3. Isi `bukti/c1-jalur-normal.txt` … `c7-log.txt` sesuai instruksi di tiap file.
4. Isi `bukti/d2-quota-fanout.txt` (kelas ≥5 peserta, `MAILER_FAIL_EVERY=3`).
5. Isi `bukti/d1/10-relay-wiring.txt` (bukti relay berjalan: log `relay_done`).
6. Lakukan percobaan pembanding D.3 (`bukti/d3-percobaan-pembanding.txt`):
   kembalikan bug #7, tunjukkan C.2 gagal, pulihkan, tunjukkan C.2 lolos.
7. Bila semua lolos: ubah `Deploy` Fix #4–#10 di CHANGELOG_FIXES.md dari `PENDING`
   menjadi `✅ LIVE <tanggal>` + angka nyata.
8. Hapus file handoff ini setelah verifikasi.

## Jangan lakukan
- Jangan menandai uji lolos tanpa menjalankannya (aturan Tugas11 #5).
- Jangan `migrate:fresh`/`db:wipe` — aturan CLAUDE.md.
- Jangan commit `logs/` atau `.env`.
