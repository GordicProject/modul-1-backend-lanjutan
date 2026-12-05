-- Migration 011: seed akun dan state modul D.2 (supervisors).
--
-- Docker-only: file ini ada HANYA di migrations/docker/ — sengaja tidak
-- ikut di-commit, karena loadtest butuh akun mhs01..mhs50 dengan
-- password yang sama untuk semua (mhs01/mhs12345), sebuah kondisi yang
-- tidak boleh terjadi di lingkungan lokal/produksi.
--
-- Seluruh instruksi idempotent: aman dijalankan ulang oleh initdb
-- postgres (yang menjalankan ulang skrip ini hanya saat volume masih kosong).

-- 1. Admin (password: admin123) — hash bcrypt cost 12 (sama dengan
-- helper.security.go).
INSERT INTO users (username, email, password, role, is_active)
VALUES ('admin', 'admin@example.com',
        '$2a$12$D6s0SarKvw3hieywjcS8C.Fw920EhTlE2Q.Crbr3odLjFqMGIt1Fy',
        'admin', TRUE)
ON CONFLICT (username) DO NOTHING;

-- 2. Pembimbing: sup01..sup03 (kuota 3) dan sup04 (kuota 10) — password: sup12345.
INSERT INTO users (username, email, password, role, is_active)
SELECT 'sup0' || i, 'sup0' || i || '@example.com',
       '$2a$12$/fjqeqLs3FxlhJb5WXGz0uVRg1XzPaOkjVUCMq/Lgk5U.hmVoMzWq',
       'user', TRUE
FROM generate_series(1, 4) AS i
ON CONFLICT (username) DO NOTHING;

-- 3. Mahasiswa: mhs01..mhs50 — password: mhs12345.
INSERT INTO users (username, email, password, role, is_active)
SELECT 'mhs' || lpad(i::text, 2, '0'), 'mhs' || lpad(i::text, 2, '0') || '@example.com',
       '$2a$12$sWhBw90AtVMzAhbp14QVl.VJj03KFqTvi3St0NQD4CzraO.mj27Iy',
       'user', TRUE
FROM generate_series(1, 50) AS i
ON CONFLICT (username) DO NOTHING;

-- 4. State mode swap (setara swap_reset.sql):
--    mhs01..mhs20 di IF101, mhs21..mhs40 di IF102; counter disinkronkan.
INSERT INTO enrollments (course_id, user_id)
SELECT c.id, u.id
FROM courses c, users u
WHERE c.code = 'IF101'
  AND u.username BETWEEN 'mhs01' AND 'mhs20'
ON CONFLICT (course_id, user_id) DO NOTHING;

INSERT INTO enrollments (course_id, user_id)
SELECT c.id, u.id
FROM courses c, users u
WHERE c.code = 'IF102'
  AND u.username BETWEEN 'mhs21' AND 'mhs40'
ON CONFLICT (course_id, user_id) DO NOTHING;

UPDATE courses c
SET enrolled_count = (SELECT COUNT(*) FROM enrollments e WHERE e.course_id = c.id);

-- 5. Baris supervisor (setara seed di 007_supervisors.sql, yang bergantung
--    akun sup01..sup04 yang baru dibuat di langkah 2).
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
