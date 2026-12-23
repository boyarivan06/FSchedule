ALTER TABLE users ADD COLUMN password_hash TEXT NOT NULL DEFAULT '';

-- У пользователя-администратора может быть только одна семья
CREATE UNIQUE INDEX families_one_per_admin ON families (admin_id) WHERE admin_id IS NOT NULL;
