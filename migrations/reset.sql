-- reset.sql — kembalikan state modul 9 sebelum SETIAP uji beban.
-- Sengaja terbatas ke akun mhs% — jangan melebarkan.
DELETE FROM enrollments
WHERE user_id IN (SELECT id FROM users WHERE username LIKE 'mhs%');
UPDATE courses c
SET enrolled_count = (SELECT COUNT(*) FROM enrollments e WHERE e.course_id = c.id);
