-- swap_reset.sql — siapkan state mode swap.
-- 20 pasang berlawanan arah: mhs01..mhs20 di IF101, mhs21..mhs40 di IF102.
-- Hapus hanya enrollments milik mhs* di dua kelas itu, lalu reset counter.

DELETE FROM enrollments e
USING courses c, users u
WHERE e.course_id = c.id
  AND e.user_id = u.id
  AND c.code IN ('IF101','IF102')
  AND u.username LIKE 'mhs%';

INSERT INTO enrollments (course_id, user_id)
SELECT c.id, u.id
FROM courses c, users u
WHERE c.code = 'IF101'
  AND u.username BETWEEN 'mhs01' AND 'mhs20';

INSERT INTO enrollments (course_id, user_id)
SELECT c.id, u.id
FROM courses c, users u
WHERE c.code = 'IF102'
  AND u.username BETWEEN 'mhs21' AND 'mhs40';

UPDATE courses c
SET enrolled_count = (SELECT COUNT(*) FROM enrollments e WHERE e.course_id = c.id)
WHERE c.code IN ('IF101','IF102');
