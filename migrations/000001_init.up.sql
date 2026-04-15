-- Enable UUID generation extension
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- 1. USERS
CREATE TABLE users (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name         TEXT NOT NULL,
    phone_number      TEXT,
    profile_photo_url TEXT,
    contact_email     TEXT UNIQUE,
    role              VARCHAR(50) NOT NULL,
    permissions       JSONB DEFAULT '{}',
    is_active         BOOLEAN DEFAULT TRUE,
    employee_id       VARCHAR(50) NOT NULL UNIQUE,
    assigned_gate_id  UUID,
    created_at        TIMESTAMPTZ DEFAULT NOW(),
    updated_at        TIMESTAMPTZ DEFAULT NOW(),
    created_by        UUID,
    updated_by        UUID
);

CREATE INDEX idx_users_role ON users (role);
CREATE INDEX idx_users_assigned_gate_id ON users (assigned_gate_id);
CREATE INDEX idx_users_created_by ON users (created_by);
CREATE INDEX idx_users_updated_by ON users (updated_by);

-- 2. GATES
CREATE TABLE gates (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    gate_name   VARCHAR(100) NOT NULL UNIQUE,
    location    TEXT,
    description TEXT,
    created_at  TIMESTAMPTZ DEFAULT NOW(),
    updated_at  TIMESTAMPTZ DEFAULT NOW()
);

-- 3. DEVICES
CREATE TABLE devices (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id         UUID NOT NULL,
    owner_type       VARCHAR(20) NOT NULL, -- 'employee' or 'visitor'
    device_type      VARCHAR(50),
    asset_tag        VARCHAR(100) UNIQUE,
    mac_address      VARCHAR(17) UNIQUE,
    pin_code         VARCHAR(10),
    brand            TEXT,
    model            TEXT,
    serial_number    TEXT,
    qr_token         TEXT UNIQUE,
    front_photo_url  TEXT,
    back_photo_url   TEXT,
    status           VARCHAR(50) DEFAULT 'pending_approval',
    approved_by      UUID,
    approved_at      TIMESTAMPTZ,
    rejection_reason TEXT,
    created_at       TIMESTAMPTZ DEFAULT NOW(),
    updated_at       TIMESTAMPTZ DEFAULT NOW(),
    created_by       UUID,
    updated_by       UUID
);

CREATE INDEX idx_devices_owner ON devices (owner_id, owner_type);
CREATE INDEX idx_devices_device_type ON devices (device_type);
CREATE INDEX idx_devices_pin_code ON devices (pin_code);
CREATE INDEX idx_devices_serial ON devices (serial_number);
CREATE INDEX idx_devices_status ON devices (status);
CREATE INDEX idx_devices_approved_by ON devices (approved_by);
CREATE INDEX idx_devices_created_by ON devices (created_by);
CREATE INDEX idx_devices_updated_by ON devices (updated_by);

-- 4. VISITORS
CREATE TABLE visitors (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name        TEXT NOT NULL,
    phone_number     VARCHAR(20) UNIQUE,
    email            TEXT,
    company_name     TEXT,
    id_card_number   TEXT,
    is_blacklisted   BOOLEAN DEFAULT FALSE,
    blacklist_reason TEXT,
    created_at       TIMESTAMPTZ DEFAULT NOW()
);

-- 5. VISITS
CREATE TABLE visits (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    visitor_id  UUID NOT NULL,
    purpose     TEXT,
    valid_from  TIMESTAMPTZ NOT NULL,
    valid_until TIMESTAMPTZ NOT NULL,
    status      VARCHAR(20) DEFAULT 'active',
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_visits_visitor ON visits (visitor_id);
CREATE INDEX idx_visits_time ON visits (valid_from, valid_until);
CREATE INDEX idx_visits_status ON visits (status);

-- 6. SCAN EVENTS
CREATE TABLE scan_events (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id      UUID,
    user_id        UUID,
    guard_id       UUID NOT NULL,
    gate_id        UUID NOT NULL,
    action         VARCHAR(10) NOT NULL,
    is_successful  BOOLEAN DEFAULT TRUE,
    failure_reason TEXT,
    timestamp      TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_scan_device ON scan_events (device_id);
CREATE INDEX idx_scan_user ON scan_events (user_id);
CREATE INDEX idx_scan_guard ON scan_events (guard_id);
CREATE INDEX idx_scan_gate ON scan_events (gate_id);
CREATE INDEX idx_scan_time ON scan_events (timestamp);

-- 7. ACCOUNTS
CREATE TABLE accounts (
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id            UUID NOT NULL,
    provider           VARCHAR(20) NOT NULL,
    provider_user_id   TEXT NOT NULL,
    email              TEXT NOT NULL,
    password_hash      TEXT,
    must_reset_password BOOLEAN DEFAULT FALSE,
    access_token       TEXT,
    refresh_token      TEXT,
    token_expires_at   TIMESTAMPTZ,
    provider_data      JSONB,
    created_at         TIMESTAMPTZ DEFAULT NOW(),
    updated_at         TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_accounts_user ON accounts (user_id);
CREATE INDEX idx_accounts_provider ON accounts (provider, provider_user_id);
CREATE INDEX idx_accounts_email ON accounts (email);

-- 8. PASSWORD RESET TOKENS
CREATE TABLE password_reset_tokens (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL,
    token      TEXT UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at    TIMESTAMPTZ,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_pwd_user ON password_reset_tokens (user_id);
CREATE UNIQUE INDEX idx_pwd_token ON password_reset_tokens (token);

-- 9. AUDIT LOGS
CREATE TABLE audit_logs (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_id    UUID,
    action      TEXT NOT NULL,
    target_type VARCHAR(50),
    target_id   UUID,
    details     JSONB,
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_audit_actor ON audit_logs (actor_id);
CREATE INDEX idx_audit_target ON audit_logs (target_id);
CREATE INDEX idx_audit_time ON audit_logs (created_at);

-- ----------------------------------------------------------------------
-- FOREIGN KEY CONSTRAINTS (added after table creation to respect order)
-- ----------------------------------------------------------------------

-- Users self‑references
ALTER TABLE users
    ADD CONSTRAINT fk_users_assigned_gate FOREIGN KEY (assigned_gate_id) REFERENCES gates(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_users_created_by   FOREIGN KEY (created_by)      REFERENCES users(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_users_updated_by   FOREIGN KEY (updated_by)      REFERENCES users(id) ON DELETE SET NULL;

-- Devices references
ALTER TABLE devices
    ADD CONSTRAINT fk_devices_approved_by FOREIGN KEY (approved_by) REFERENCES users(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_devices_created_by  FOREIGN KEY (created_by)  REFERENCES users(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_devices_updated_by  FOREIGN KEY (updated_by)  REFERENCES users(id) ON DELETE SET NULL;

-- Visits -> Visitors
ALTER TABLE visits
    ADD CONSTRAINT fk_visits_visitor FOREIGN KEY (visitor_id) REFERENCES visitors(id) ON DELETE RESTRICT;

-- ScanEvents references
ALTER TABLE scan_events
    ADD CONSTRAINT fk_scan_device FOREIGN KEY (device_id) REFERENCES devices(id) ON DELETE SET NULL,
    ADD CONSTRAINT fk_scan_user   FOREIGN KEY (user_id)   REFERENCES users(id)   ON DELETE SET NULL,
    ADD CONSTRAINT fk_scan_guard  FOREIGN KEY (guard_id)  REFERENCES users(id)   ON DELETE RESTRICT,
    ADD CONSTRAINT fk_scan_gate   FOREIGN KEY (gate_id)   REFERENCES gates(id)   ON DELETE RESTRICT;

-- Accounts -> Users
ALTER TABLE accounts
    ADD CONSTRAINT fk_accounts_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE RESTRICT;

-- PasswordResetTokens -> Users
ALTER TABLE password_reset_tokens
    ADD CONSTRAINT fk_pwd_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE;

-- AuditLogs -> Users
ALTER TABLE audit_logs
    ADD CONSTRAINT fk_audit_actor FOREIGN KEY (actor_id) REFERENCES users(id) ON DELETE SET NULL;