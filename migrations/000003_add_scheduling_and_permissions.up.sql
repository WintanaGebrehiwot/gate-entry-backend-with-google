-- ============================================================
-- 000003_add_scheduling_and_permissions.up.sql
-- Adds:
--   - national_id to users and visitors
--   - is_super_admin to users
--   - schedules table with constraints and indexes
-- ============================================================

-- 1. Extend users table
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS national_id    VARCHAR(50),
    ADD COLUMN IF NOT EXISTS is_super_admin BOOLEAN NOT NULL DEFAULT FALSE;

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_national_id ON users (national_id);

-- 2. Extend visitors table
ALTER TABLE visitors
    ADD COLUMN IF NOT EXISTS national_id VARCHAR(50);

CREATE UNIQUE INDEX IF NOT EXISTS idx_visitors_national_id ON visitors (national_id);

-- 3. Create schedules table
CREATE TABLE IF NOT EXISTS schedules (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    guard_id   UUID NOT NULL,
    gate_id    UUID NOT NULL,
    start_time TIMESTAMPTZ NOT NULL,
    end_time   TIMESTAMPTZ NOT NULL,
    status     VARCHAR(20) DEFAULT 'active' CHECK (status IN ('active','completed','cancelled')),
    created_by UUID,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_schedules_guard FOREIGN KEY (guard_id) REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_schedules_gate  FOREIGN KEY (gate_id)  REFERENCES gates(id) ON DELETE CASCADE,
    CONSTRAINT fk_schedules_creator FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
);

-- Indexes for schedules
CREATE INDEX IF NOT EXISTS idx_schedules_guard ON schedules (guard_id);
CREATE INDEX IF NOT EXISTS idx_schedules_gate  ON schedules (gate_id);
CREATE INDEX IF NOT EXISTS idx_schedules_time  ON schedules (start_time, end_time);
CREATE INDEX IF NOT EXISTS idx_schedules_status ON schedules (status);