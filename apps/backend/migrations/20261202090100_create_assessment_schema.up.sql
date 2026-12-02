-- up: create_assessment_schema
--
-- Struktur: assessments (dengan versi) -> assessment_sections -> questions ->
-- question_choices, dan attempts -> attempt_answers -> attempt_answer_choices.
--
-- Keputusan desain (liat docs/assessment-schema.md):
--   * Setiap versi assessment = SATU baris di tabel assessments.
--     `lineage_id` mengikat semua versi dari ujian yang sama.
--   * Attempt menunjuk baris versi tertentu, jadi riwayat nilai tidak
--     berubah ketika soal diedit (versi baru = baris baru).
--   * Penilaian pilihan ganda: all-or-nothing.
--   * passing_score dalam persen (0-100).
--   * `points` question di-snapshot ke attempt_answers.points_possible dan
--     totalnya ke attempts.max_score saat attempt dibuat.

-- =====================================================================
-- courses: minimal, hanya untuk mengikat assessment (opsional).
-- =====================================================================
CREATE TABLE courses (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    title       TEXT        NOT NULL,
    description TEXT,
    created_by  UUID        NOT NULL REFERENCES users (id),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TYPE assessment_status AS ENUM ('draft', 'published', 'archived');
CREATE TYPE question_type     AS ENUM ('single_choice', 'multiple_choice', 'short_answer', 'essay');
CREATE TYPE attempt_status    AS ENUM ('in_progress', 'submitted', 'expired', 'graded');

-- =====================================================================
-- assessments: bank ujian. Satu baris = satu versi.
-- =====================================================================
CREATE TABLE assessments (
    id                 UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    lineage_id         UUID        NOT NULL,
    version            INT         NOT NULL DEFAULT 1 CHECK (version >= 1),
    course_id          UUID        REFERENCES courses (id),
    title              TEXT        NOT NULL,
    description        TEXT,
    instructions       TEXT,
    status             assessment_status NOT NULL DEFAULT 'draft',
    time_limit_minutes INT         CHECK (time_limit_minutes IS NULL OR time_limit_minutes > 0),
    passing_score      NUMERIC (5, 2) CHECK (passing_score IS NULL OR (passing_score >= 0 AND passing_score <= 100)),
    max_attempts       INT         CHECK (max_attempts IS NULL OR max_attempts >= 1),
    created_by         UUID        NOT NULL REFERENCES users (id),
    published_at       TIMESTAMPTZ,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),

    -- Satu nomor versi hanya boleh dipakai sekali per lineage.
    CONSTRAINT uq_assessments_lineage_version UNIQUE (lineage_id, version),
    -- Hanya versi published yang punya published_at.
    CONSTRAINT ck_assessments_published_at
        CHECK ((status = 'published') = (published_at IS NOT NULL))
);

CREATE INDEX idx_assessments_course ON assessments (course_id);
CREATE INDEX idx_assessments_latest_published
    ON assessments (lineage_id, version DESC)
    WHERE status = 'published';

-- =====================================================================
-- assessment_sections: pengelompokan soal dalam satu versi assessment.
-- =====================================================================
CREATE TABLE assessment_sections (
    id                 UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    assessment_id      UUID        NOT NULL REFERENCES assessments (id) ON DELETE CASCADE,
    title              TEXT        NOT NULL,
    description        TEXT,
    position           INT         NOT NULL CHECK (position >= 1),
    time_limit_minutes INT         CHECK (time_limit_minutes IS NULL OR time_limit_minutes > 0),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT uq_assessment_sections_position UNIQUE (assessment_id, position)
);

-- =====================================================================
-- questions: soal dalam satu section.
-- `model_answer` hanya untuk short_answer/essay; kunci jawaban pilihan
-- ganda ada di question_choices.is_correct. Keduanya TIDAK BOLEH ikut
-- dikirim ke klien sebelum attempt selesai (aturan aplikasi).
-- =====================================================================
CREATE TABLE questions (
    id           UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    section_id   UUID         NOT NULL REFERENCES assessment_sections (id) ON DELETE CASCADE,
    type         question_type NOT NULL,
    text         TEXT         NOT NULL,
    points       NUMERIC (6, 2) NOT NULL DEFAULT 1 CHECK (points > 0),
    model_answer TEXT,
    position     INT          NOT NULL CHECK (position >= 1),
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),

    CONSTRAINT uq_questions_position UNIQUE (section_id, position),
    -- Pilihan ganda tidak boleh punya model_answer inline.
    CONSTRAINT ck_questions_model_answer_type
        CHECK (type IN ('short_answer', 'essay') OR model_answer IS NULL)
);

-- =====================================================================
-- question_choices: pilihan jawaban untuk single_choice/multiple_choice.
-- Aturan "pilihan hanya untuk tipe choice" dijaga di aplikasi (aturan 8).
-- =====================================================================
CREATE TABLE question_choices (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    question_id UUID        NOT NULL REFERENCES questions (id) ON DELETE CASCADE,
    content     TEXT        NOT NULL,
    is_correct  BOOLEAN     NOT NULL DEFAULT FALSE,
    position    INT         NOT NULL CHECK (position >= 1),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT uq_question_choices_position UNIQUE (question_id, position)
);

CREATE INDEX idx_question_choices_question ON question_choices (question_id);

-- =====================================================================
-- attempts: satu sesi pengerjaan oleh satu peserta pada satu VERSI
-- assessment. Waktu dihitung server (aturan 4).
-- =====================================================================
CREATE TABLE attempts (
    id             UUID           PRIMARY KEY DEFAULT gen_random_uuid(),
    assessment_id  UUID           NOT NULL REFERENCES assessments (id),
    user_id        UUID           NOT NULL REFERENCES users (id),
    attempt_number INT            NOT NULL CHECK (attempt_number >= 1),
    status         attempt_status NOT NULL DEFAULT 'in_progress',
    started_at     TIMESTAMPTZ    NOT NULL DEFAULT now(),
    deadline_at    TIMESTAMPTZ    NOT NULL,
    submitted_at   TIMESTAMPTZ,
    expired_at     TIMESTAMPTZ,
    graded_at      TIMESTAMPTZ,
    graded_by      UUID           REFERENCES users (id),
    max_score      NUMERIC (8, 2), -- snapshot total poin saat attempt dibuat
    total_score    NUMERIC (8, 2),
    passed         BOOLEAN,
    created_at     TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ    NOT NULL DEFAULT now(),

    -- Nomor attempt berurutan per peserta per versi (aturan 3).
    CONSTRAINT uq_attempts_number UNIQUE (assessment_id, user_id, attempt_number),
    CONSTRAINT ck_attempts_deadline CHECK (deadline_at > started_at),
    -- Submit hanya tercatat untuk attempt yang memang submitted/graded.
    CONSTRAINT ck_attempts_submitted_at
        CHECK ((status IN ('submitted', 'graded')) = (submitted_at IS NOT NULL)),
    -- Attempt graded wajib punya skor final (aturan 7).
    CONSTRAINT ck_attempts_graded_scores
        CHECK (status <> 'graded' OR (total_score IS NOT NULL AND max_score IS NOT NULL AND passed IS NOT NULL))
);

CREATE INDEX idx_attempts_user ON attempts (user_id);
-- Satu attempt in_progress per peserta per versi.
CREATE UNIQUE INDEX uq_attempts_open ON attempts (assessment_id, user_id) WHERE status = 'in_progress';

-- =====================================================================
-- attempt_answers: jawaban peserta untuk satu soal dalam satu attempt.
-- points_possible = snapshot questions.points saat attempt dibuat, jadi
-- nilai lama tetap akurat walau soal diedit (aturan 7).
-- =====================================================================
CREATE TABLE attempt_answers (
    id              UUID          PRIMARY KEY DEFAULT gen_random_uuid(),
    attempt_id      UUID          NOT NULL REFERENCES attempts (id) ON DELETE CASCADE,
    question_id     UUID          NOT NULL REFERENCES questions (id),
    answer_text     TEXT,          -- jawaban short_answer/essay
    points_possible NUMERIC (6, 2) NOT NULL CHECK (points_possible >= 0),
    points_earned   NUMERIC (6, 2) CHECK (points_earned IS NULL OR (points_earned >= 0 AND points_earned <= points_possible)),
    is_correct     BOOLEAN,
    feedback        TEXT,
    graded_by       UUID          REFERENCES users (id),
    graded_at       TIMESTAMPTZ,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),

    CONSTRAINT uq_attempt_answers_question UNIQUE (attempt_id, question_id)
);

-- =====================================================================
-- attempt_answer_choices: pilihan yang dipilih peserta (many-to-many).
-- =====================================================================
CREATE TABLE attempt_answer_choices (
    attempt_answer_id  UUID        NOT NULL REFERENCES attempt_answers (id) ON DELETE CASCADE,
    question_choice_id UUID        NOT NULL REFERENCES question_choices (id),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),

    PRIMARY KEY (attempt_answer_id, question_choice_id)
);

CREATE INDEX idx_attempt_answer_choices_choice ON attempt_answer_choices (question_choice_id);
