-- Migration 009: UNIQUE (outbox_id, user_id) pada notifications
-- psql -U postgres -d praktikum_backend -f migrations/009_notifications_user_unique.sql
--
-- Sebelumnya UNIQUE hanya pada outbox_id, sehingga hanya SATU notifikasi
-- per event yang bisa tercatat. Event "course.quota_changed" di-fan-out
-- CourseService menjadi beberapa baris outbox — satu per mahasiswa — dan
-- setiap task harus mencatat notifikasi untuk user-nya sendiri.
--
-- Idempotency key menjadi pasangan (outbox_id, user_id), bukan outbox_id
-- tunggal: dua task berbeda boleh mengirim ke user yang sama selama
-- outbox_id-nya berbeda, tetapi task yang sama (outbox_id + user_id yang
-- sama) hanya tercatat sekali.
--
-- Constraint lama (UNIQUE outbox_id) dihapus; tidak ada data yang
-- melanggar karena event sebelumnya selalu per-mahasiswa tunggal.

ALTER TABLE notifications
    DROP CONSTRAINT IF EXISTS notifications_outbox_unique;

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'notifications_outbox_user_unique'
  ) THEN
    ALTER TABLE notifications
        ADD CONSTRAINT notifications_outbox_user_unique UNIQUE (outbox_id, user_id);
  END IF;
END
$$;
