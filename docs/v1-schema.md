**final schema without any ENUMs**:

```sql
-- ======================================================
-- GATE ENTRY/EXIT MANAGEMENT SYSTEM (V7 - no enums)
-- ======================================================

-- ======================================================
-- 1. USERS
-- ======================================================
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    full_name VARCHAR(255) NOT NULL,
    phone_number VARCHAR(20),
    profile_photo_url TEXT,

    contact_email VARCHAR(255) UNIQUE,
    role VARCHAR(50) NOT NULL,                     -- 'employee', 'system_admin', 'guard'
    permissions JSONB DEFAULT '{}',

    is_active BOOLEAN DEFAULT TRUE,

    employee_id VARCHAR(50) NOT NULL UNIQUE,
    assigned_gate_id UUID REFERENCES gates(id) ON DELETE SET NULL,

    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),
    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    updated_by UUID REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX idx_users_role ON users(role);
CREATE INDEX idx_users_contact_email ON users(contact_email);

-- ======================================================
-- 2. GATES
-- ======================================================
CREATE TABLE gates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    gate_name VARCHAR(100) NOT NULL UNIQUE,
    location VARCHAR(255),
    description TEXT,

    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);

-- ======================================================
-- 3. DEVICES
-- ======================================================
CREATE TABLE devices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    owner_id UUID NOT NULL,
    owner_type VARCHAR(20) NOT NULL,               -- 'employee' or 'visitor'

    device_type VARCHAR(50),
    asset_tag VARCHAR(100) UNIQUE,
    mac_address VARCHAR(17) UNIQUE,
    pin_code VARCHAR(10),

    brand VARCHAR(100),
    model VARCHAR(100),
    serial_number VARCHAR(255),

    qr_token VARCHAR(255) UNIQUE,

    front_photo_url TEXT,
    back_photo_url TEXT,

    status VARCHAR(50) DEFAULT 'pending_approval', -- 'pending_approval', 'approved', 'rejected', 'active'
    approved_by UUID REFERENCES users(id) ON DELETE SET NULL,
    approved_at TIMESTAMPTZ,
    rejection_reason TEXT,

    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    created_by UUID REFERENCES users(id) ON DELETE SET NULL,
    updated_by UUID REFERENCES users(id) ON DELETE SET NULL
);

CREATE INDEX idx_devices_owner ON devices(owner_id, owner_type);
CREATE INDEX idx_devices_status ON devices(status);
CREATE INDEX idx_devices_serial ON devices(serial_number);
CREATE INDEX idx_devices_qr ON devices(qr_token);
CREATE INDEX idx_devices_device_type ON devices(device_type);
CREATE INDEX idx_devices_asset_tag ON devices(asset_tag);
CREATE INDEX idx_devices_mac_address ON devices(mac_address);
CREATE INDEX idx_devices_pin_code ON devices(pin_code);

CREATE UNIQUE INDEX idx_devices_serial_active 
ON devices(serial_number)
WHERE status IN ('approved', 'active');

-- ======================================================
-- 4. SCAN EVENTS
-- ======================================================
CREATE TABLE scan_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    device_id UUID REFERENCES devices(id) ON DELETE SET NULL,
    user_id UUID REFERENCES users(id) ON DELETE SET NULL,

    guard_id UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    gate_id UUID NOT NULL REFERENCES gates(id) ON DELETE RESTRICT,

    action VARCHAR(10) NOT NULL,                   -- 'IN' or 'OUT'

    is_successful BOOLEAN DEFAULT TRUE,
    failure_reason TEXT,

    timestamp TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_scan_device ON scan_events(device_id);
CREATE INDEX idx_scan_user ON scan_events(user_id);
CREATE INDEX idx_scan_guard ON scan_events(guard_id);
CREATE INDEX idx_scan_gate ON scan_events(gate_id);
CREATE INDEX idx_scan_time ON scan_events(timestamp);

-- ======================================================
-- 5. VISITORS
-- ======================================================
CREATE TABLE visitors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    full_name VARCHAR(255) NOT NULL,
    phone_number VARCHAR(20) UNIQUE,
    email VARCHAR(255),

    company_name VARCHAR(255),
    id_card_number VARCHAR(100),

    is_blacklisted BOOLEAN DEFAULT FALSE,
    blacklist_reason TEXT,

    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_visitors_phone ON visitors(phone_number);

-- ======================================================
-- 6. VISITS
-- ======================================================
CREATE TABLE visits (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    visitor_id UUID NOT NULL REFERENCES visitors(id) ON DELETE CASCADE,
    purpose TEXT,

    valid_from TIMESTAMPTZ NOT NULL,
    valid_until TIMESTAMPTZ NOT NULL,

    status VARCHAR(20) DEFAULT 'active',           -- 'rejected', 'active', 'expired'

    created_at TIMESTAMPTZ DEFAULT NOW(),

    CONSTRAINT check_valid_dates CHECK (valid_from <= valid_until)
);

CREATE INDEX idx_visits_visitor ON visits(visitor_id);
CREATE INDEX idx_visits_time ON visits(valid_from, valid_until);

-- ======================================================
-- 7. ACCOUNTS
-- ======================================================
CREATE TABLE accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    provider VARCHAR(20) NOT NULL,                 -- 'email', 'google', 'microsoft'
    provider_user_id VARCHAR(255) NOT NULL,

    email VARCHAR(255) NOT NULL,

    password_hash VARCHAR(255),
    must_reset_password BOOLEAN DEFAULT FALSE,

    access_token TEXT,
    refresh_token TEXT,
    token_expires_at TIMESTAMPTZ,

    provider_data JSONB,

    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE(provider, provider_user_id)
);

CREATE INDEX idx_accounts_user ON accounts(user_id);
CREATE INDEX idx_accounts_provider ON accounts(provider, provider_user_id);
CREATE INDEX idx_accounts_email ON accounts(email);

-- ======================================================
-- 8. PASSWORD RESET TOKENS
-- ======================================================
CREATE TABLE password_reset_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,

    token VARCHAR(255) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    used_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_pwd_token ON password_reset_tokens(token);

-- ======================================================
-- 9. AUDIT LOGS
-- ======================================================
CREATE TABLE audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    actor_id UUID REFERENCES users(id) ON DELETE SET NULL,
    action VARCHAR(100) NOT NULL,

    target_type VARCHAR(50),
    target_id UUID,

    details JSONB,

    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_audit_actor ON audit_logs(actor_id);
CREATE INDEX idx_audit_target ON audit_logs(target_type, target_id);
CREATE INDEX idx_audit_time ON audit_logs(created_at);
```

### Summary of changes (no ENUMs)
- Removed all `CREATE TYPE` statements.
- Replaced enum columns with `VARCHAR` (with appropriate lengths).
- Default values are now string literals (e.g., `'active'`, `'pending_approval'`, `'IN'`).
- All validation will be handled in the backend application (e.g., using Go enums or validation functions).

This makes schema evolution easier – you can add new roles, statuses, or providers without running `ALTER TYPE` migrations.