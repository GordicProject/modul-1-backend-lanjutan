-- Modul 7 (D.3): index untuk cursor pagination student.
-- Urutan column dan arah DESC HARUS sama persis dengan ORDER BY
-- pada query FindAfterCursor: ORDER BY created_at DESC, id DESC.
-- Tanpa index ini, PostgreSQL akan melakukan full table scan setiap
-- request cursor; dengan index, ia melompat langsung ke posisi
-- cursor tanpa membaca baris-baris sebelumnya.
CREATE INDEX IF NOT EXISTS students_created_at_id_desc_idx
    ON students (created_at DESC, id DESC);
