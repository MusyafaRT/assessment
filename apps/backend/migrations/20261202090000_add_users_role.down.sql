-- down: add_users_role

ALTER TABLE users DROP COLUMN IF EXISTS role;

DROP TYPE IF EXISTS user_role;
