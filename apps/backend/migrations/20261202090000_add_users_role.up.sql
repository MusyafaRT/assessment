-- up: add_users_role

-- Brief bagian 2: permission detail di luar scope, cukup users.role.
CREATE TYPE user_role AS ENUM ('student', 'instructor', 'admin');

ALTER TABLE users
    ADD COLUMN role user_role NOT NULL DEFAULT 'student';
