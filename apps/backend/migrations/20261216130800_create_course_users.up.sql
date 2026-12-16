CREATE TABLE IF NOT EXISTS course_users (
    course_id  UUID        NOT NULL REFERENCES courses (id) ON DELETE CASCADE,
    user_id    UUID        NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (course_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_course_users_user_id ON course_users (user_id);
