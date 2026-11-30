CREATE TABLE IF NOT EXISTS students (
    id          SERIAL PRIMARY KEY,
    nim         VARCHAR(20) NOT NULL,
    name        VARCHAR(50) NOT NULL,
    grade       DOUBLE PRECISION NOT NULL DEFAULT 0,
    is_active   BOOLEAN NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT students_grade_check CHECK (grade >= 0 AND grade <= 100),
    CONSTRAINT students_nim_key UNIQUE (nim)
);

CREATE INDEX IF NOT EXISTS students_grade_idx ON students (grade);
