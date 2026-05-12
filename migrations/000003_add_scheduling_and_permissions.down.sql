-- ============================================================
-- 000003_add_scheduling_and_permissions.down.sql
-- Reverts the changes made in the up migration
-- ============================================================

-- 1. Drop schedules table
DROP TABLE IF EXISTS schedules;

-- 2. Remove columns from users
ALTER TABLE users
    DROP COLUMN IF EXISTS national_id,
    DROP COLUMN IF EXISTS is_super_admin;

-- 3. Remove columns from visitors
ALTER TABLE visitors
    DROP COLUMN IF EXISTS national_id;

-- (Indexes are dropped automatically with columns or table)