-- Migration 008: transactional outbox dan catatan notifikasi
-- psql -U postgres -d praktikum_backend -f migrations/008_outbox.sql

-- outbox: "kotak surat keluar" milik database. Event dicatat DI DALAM
-- transaction yang sama dengan perubahan datanya.
CREATE TABLE IF NOT EXISTS outbox (
    id           BIGSERIAL PRIMARY KEY,
    event_type   VARCHAR(50) NOT NULL,
    payload      JSONB NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    -- NULL berarti belum di-publish ke queue.
    published_at TIMESTAMPTZ NULL
);

-- Partial index: tetap kecil walau outbox tumbuh jutaan baris.
CREATE INDEX IF NOT EXISTS outbox_unpublished_idx
    ON outbox (id) WHERE published_at IS NULL;

-- notifications: bukti bahwa sebuah event SUDAH dikirimkan.
-- UNIQUE (outbox_id) adalah idempotency key.
-- outbox_id sengaja TIDAK diberi FOREIGN KEY ke outbox (outbox suatu saat
-- dibersihkan, riwayat notifikasi mahasiswa harus tetap ada).
CREATE TABLE IF NOT EXISTS notifications (
    id        BIGSERIAL PRIMARY KEY,
    outbox_id BIGINT NOT NULL,
    user_id   INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    channel   VARCHAR(20) NOT NULL,
    subject   VARCHAR(200) NOT NULL,
    body      TEXT NOT NULL,
    sent_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT notifications_outbox_unique UNIQUE (outbox_id)
);

CREATE INDEX IF NOT EXISTS notifications_user_idx
    ON notifications (user_id, outbox_id DESC);
