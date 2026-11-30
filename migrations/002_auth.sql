-- Table users: pemakai aplikasi. Password disimpan sebagai hash bcrypt
-- (kolom password), bukan teks apa adanya. Kolom role disiapkan sekarang
-- tetapi baru akan dipakai pada pertemuan berikutnya (authorization).
CREATE TABLE IF NOT EXISTS users (
  id         SERIAL PRIMARY KEY,
  username   VARCHAR(50)  NOT NULL UNIQUE,
  email      VARCHAR(100) NOT NULL UNIQUE,
  password   TEXT         NOT NULL,   -- hash bcrypt, bukan password asli
  role       VARCHAR(20)  NOT NULL DEFAULT 'user',
  is_active  BOOLEAN      NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- Refresh token disimpan sebagai HASH (SHA-256), bukan nilai aslinya.
-- Bila database bocor, penyerang tidak bisa memakai refresh token untuk
-- mengambil access token baru.
CREATE TABLE IF NOT EXISTS refresh_tokens (
  id         BIGSERIAL PRIMARY KEY,
  user_id    INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash TEXT NOT NULL UNIQUE,
  expires_at TIMESTAMPTZ NOT NULL,
  revoked_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS refresh_tokens_user_id_idx
  ON refresh_tokens (user_id);
