-- Revert: make column NOT NULL again (beware of existing NULL values)
UPDATE users SET employee_id = 'LEGACY-' || id WHERE employee_id IS NULL;
ALTER TABLE users ALTER COLUMN employee_id SET NOT NULL;