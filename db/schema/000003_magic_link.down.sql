DROP TABLE IF EXISTS magic_link_tokens;
ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_users_email_lowercase;
DROP INDEX IF EXISTS idx_users_email_lower;
ALTER TABLE users ALTER COLUMN google_sub SET NOT NULL;
