-- Migration 007: pembimbing tugas akhir (modul D.2).
-- psql -U postgres -d praktikum_backend -f migrations/007_supervisors.sql
--
-- Dua tabel:
--   supervisors    — profil kuota pembimbing + counter + version
--   supervisions   — relasi "pembimbing <-> mahasiswa yang dibimbing"
--
-- supervisors.user_id merujuk users.id. Satu user boleh hanya punya
-- SATU baris supervisor (UNIQUE) — jadi endpoint PATCH /supervisors/:id
-- dan quota update memakai id supervisor, bukan user_id.
--
-- supervised_count adalah counter denormalisasi; CHECK constraint
-- menjadi jaring pengaman bila bug kode membuat angkanya melewati quota.

CREATE TABLE IF NOT EXISTS supervisors (
    id SERIAL PRIMARY KEY,
    user_id INTEGER NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    quota INTEGER NOT NULL CHECK (quota > 0) DEFAULT 3,
    supervised_count INTEGER NOT NULL DEFAULT 0 CHECK (supervised_count >= 0),
    version INTEGER NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT supervisors_count_within_quota
        CHECK (supervised_count <= quota)
);

CREATE TABLE IF NOT EXISTS supervisions (
    id BIGSERIAL PRIMARY KEY,
    supervisor_id INTEGER NOT NULL REFERENCES supervisors(id) ON DELETE CASCADE,
    user_id INTEGER NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    assigned_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    -- Satu mahasiswa hanya boleh memiliki SATU pembimbing, dijamin di level database.
    CONSTRAINT supervisions_user_unique UNIQUE (user_id)
);
CREATE INDEX IF NOT EXISTS supervisions_user_idx ON supervisions (user_id);

-- Seed 2 pembimbing untuk keperluan loadtest (kuota 3 dan kuota 10).
INSERT INTO supervisors (user_id, quota)
SELECT u.id, 3
FROM users u
WHERE u.username IN ('sup01', 'sup02', 'sup03')
ON CONFLICT (user_id) DO NOTHING;

INSERT INTO supervisors (user_id, quota)
SELECT u.id, 10
FROM users u
WHERE u.username = 'sup04'
ON CONFLICT (user_id) DO NOTHING;
