# Modul 11 — Uji C.1–C.7 & Percobaan Pembanding D.3 (butuh Redis)
Status: DITUNDA · Service: api-students (latihan-fiber) · Diperbarui: 2026-12-03

## Sedang dikerjakan
Tidak ada yang berjalan. Kode sudah diperbaiki & build bersih; blokir murni
lingkungan (Redis tidak terpasang di mesin sesi ini).

## Status terakhir (terbukti)
- 9 kesalahan D.1 diperbaiki; `go build ./... && go vet ./...` bersih.
- CHANGELOG_FIXES.md berisi Fix #1–#9 (Fix #1–#3 `✅ LIVE` compiler;
  #4–#9 `PENDING` uji Redis).
- Bukti D.1 lengkap: `bukti/d1/01…06-*` (sebelum/sesudah tiap bug).
- Dokumen `11.md` (D.1–D.4) sudah ditulis, D.4.4 Opsi B memakai `outbox_id`.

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
5. Lakukan percobaan pembanding D.3 (`bukti/d3-percobaan-pembanding.txt`):
   kembalikan bug #7, tunjukkan C.2 gagal, pulihkan, tunjukkan C.2 lolos.
6. Bila semua lolos: ubah `Deploy` Fix #4–#9 di CHANGELOG_FIXES.md dari `PENDING`
   menjadi `✅ LIVE <tanggal>` + angka nyata.
7. Hapus file handoff ini setelah verifikasi.

## Jangan lakukan
- Jangan menandai uji lolos tanpa menjalankannya (aturan Tugas11 #5).
- Jangan `migrate:fresh`/`db:wipe` — aturan CLAUDE.md.
- Jangan commit `logs/` atau `.env`.
