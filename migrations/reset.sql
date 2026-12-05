-- reset.sql — kembalikan state modul 9 sebelum SETIAP uji beban.
-- Sengaja terbatas ke akun mhs% — jangan melebarkan.
--
-- Perhatian: file ini JANGAN ikut dijalankan otomatis oleh initdb Docker
-- (migrations/ ter-mount ke /docker-entrypoint-initdb.d) karena akan
-- menghapus seed enrollments dari 011_seed_mhs.sql di langkah swap.
-- Di Docker, gunakan psql manual:
--   docker compose exec -T postgres psql -U postgres -d praktikum_backend -f ...
DELETE FROM enrollments
WHERE user_id IN (SELECT id FROM users WHERE username LIKE 'mhs%');
UPDATE courses c
SET enrolled_count = (SELECT COUNT(*) FROM enrollments e WHERE e.course_id = c.id);
