DROP INDEX IF EXISTS families_one_per_admin;
ALTER TABLE users DROP COLUMN IF EXISTS password_hash;
