-- ============================================================
-- Gate Entry System – Full Schema & Seed Data (init.sql)
-- ============================================================

-- 1. GATES
CREATE TABLE IF NOT EXISTS gates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    gate_name VARCHAR(100) NOT NULL,
    location VARCHAR(255),
    description TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- 2. USERS (employee_id is now optional, profile_photo_url added)
CREATE TABLE IF NOT EXISTS users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name VARCHAR(255) NOT NULL,
    phone_number VARCHAR(50),
    profile_photo_url TEXT,
    contact_email VARCHAR(255) UNIQUE,
    role VARCHAR(50) NOT NULL,
    permissions JSONB DEFAULT '{}',
    is_active BOOLEAN DEFAULT TRUE,
    employee_id VARCHAR(50) UNIQUE,                 -- no longer NOT NULL
    national_id VARCHAR(50),
    is_super_admin BOOLEAN NOT NULL DEFAULT FALSE,
    assigned_gate_id UUID,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by UUID,
    updated_by UUID,
    CONSTRAINT fk_users_gate FOREIGN KEY (assigned_gate_id) REFERENCES gates(id),
    CONSTRAINT fk_users_created_by FOREIGN KEY (created_by) REFERENCES users(id),
    CONSTRAINT fk_users_updated_by FOREIGN KEY (updated_by) REFERENCES users(id)
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_national_id ON users (national_id);

-- 3. VISITORS (unchanged)
CREATE TABLE IF NOT EXISTS visitors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name VARCHAR(255) NOT NULL,
    phone_number VARCHAR(20),
    email VARCHAR(255),
    company_name VARCHAR(255),
    id_card_number VARCHAR(100),
    national_id VARCHAR(50),
    is_blacklisted BOOLEAN DEFAULT FALSE,
    blacklist_reason TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_visitors_national_id ON visitors (national_id);

-- 4. DEVICES
CREATE TABLE IF NOT EXISTS devices (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_id UUID NOT NULL,
    owner_type VARCHAR(20) NOT NULL,
    device_type VARCHAR(50),
    asset_tag VARCHAR(100) UNIQUE,
    mac_address VARCHAR(17) UNIQUE,
    pin_code VARCHAR(10),
    brand VARCHAR(100),
    model VARCHAR(100),
    serial_number VARCHAR(100),
    qr_token VARCHAR(255) UNIQUE,
    front_photo_url TEXT,
    back_photo_url TEXT,
    status VARCHAR(50) DEFAULT 'pending_approval',
    approved_by UUID,
    approved_at TIMESTAMP WITH TIME ZONE,
    rejection_reason TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_by UUID,
    updated_by UUID,
    CONSTRAINT fk_devices_approved_by FOREIGN KEY (approved_by) REFERENCES users(id),
    CONSTRAINT fk_devices_created_by FOREIGN KEY (created_by) REFERENCES users(id),
    CONSTRAINT fk_devices_updated_by FOREIGN KEY (updated_by) REFERENCES users(id)
);

-- 5. VISITS
CREATE TABLE IF NOT EXISTS visits (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    visitor_id UUID NOT NULL,
    purpose TEXT,
    valid_from TIMESTAMP WITH TIME ZONE NOT NULL,
    valid_until TIMESTAMP WITH TIME ZONE NOT NULL,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_visits_visitor FOREIGN KEY (visitor_id) REFERENCES visitors(id)
);

-- 6. SCAN EVENTS
CREATE TABLE IF NOT EXISTS scan_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    device_id UUID,
    user_id UUID,
    guard_id UUID NOT NULL,
    gate_id UUID NOT NULL,
    action VARCHAR(10) NOT NULL,
    is_successful BOOLEAN DEFAULT TRUE,
    failure_reason TEXT,
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_scan_device FOREIGN KEY (device_id) REFERENCES devices(id),
    CONSTRAINT fk_scan_user FOREIGN KEY (user_id) REFERENCES users(id),
    CONSTRAINT fk_scan_guard FOREIGN KEY (guard_id) REFERENCES users(id),
    CONSTRAINT fk_scan_gate FOREIGN KEY (gate_id) REFERENCES gates(id)
);

-- 7. ACCOUNTS
CREATE TABLE IF NOT EXISTS accounts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    provider VARCHAR(20) NOT NULL,
    provider_user_id VARCHAR(255) NOT NULL,
    email VARCHAR(255) NOT NULL,
    password_hash TEXT,
    must_reset_password BOOLEAN DEFAULT FALSE,
    access_token TEXT,
    refresh_token TEXT,
    token_expires_at TIMESTAMP WITH TIME ZONE,
    provider_data JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_accounts_user FOREIGN KEY (user_id) REFERENCES users(id)
);

-- 8. PASSWORD RESET TOKENS
CREATE TABLE IF NOT EXISTS password_reset_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL,
    token VARCHAR(255) UNIQUE NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    used_at TIMESTAMP WITH TIME ZONE,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_pwd_user FOREIGN KEY (user_id) REFERENCES users(id)
);

-- 9. AUDIT LOGS
CREATE TABLE IF NOT EXISTS audit_logs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    actor_id UUID,
    action VARCHAR(255) NOT NULL,
    target_type VARCHAR(50),
    target_id UUID,
    details JSONB,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_audit_actor FOREIGN KEY (actor_id) REFERENCES users(id)
);

-- 10. SESSIONS
CREATE TABLE IF NOT EXISTS sessions (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id       UUID NOT NULL,
    refresh_token TEXT NOT NULL UNIQUE,
    device_info   TEXT,
    ip_address    VARCHAR(45),
    expires_at    TIMESTAMPTZ NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked       BOOLEAN NOT NULL DEFAULT FALSE,
    CONSTRAINT fk_sessions_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
);
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions(user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_refresh_token ON sessions(refresh_token);

-- 11. SCHEDULES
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
    CONSTRAINT fk_schedules_guard   FOREIGN KEY (guard_id)   REFERENCES users(id) ON DELETE CASCADE,
    CONSTRAINT fk_schedules_gate    FOREIGN KEY (gate_id)    REFERENCES gates(id) ON DELETE CASCADE,
    CONSTRAINT fk_schedules_creator FOREIGN KEY (created_by) REFERENCES users(id) ON DELETE SET NULL
);
CREATE INDEX IF NOT EXISTS idx_schedules_guard ON schedules(guard_id);
CREATE INDEX IF NOT EXISTS idx_schedules_gate  ON schedules(gate_id);
CREATE INDEX IF NOT EXISTS idx_schedules_time  ON schedules(start_time, end_time);
CREATE INDEX IF NOT EXISTS idx_schedules_status ON schedules(status);

-- ============================================================
-- SEED DATA (with profile photos and nullable employee_id)
-- ============================================================

-- 1. GATES
INSERT INTO gates (id, gate_name, location, description) VALUES
('11111111-1111-1111-1111-111111111101', 'Main Entrance', 'Building A Front', 'Primary entry point for employees'),
('11111111-1111-1111-1111-111111111102', 'Back Gate', 'Building A Rear', 'Loading dock access'),
('11111111-1111-1111-1111-111111111103', 'Parking Gate A', 'Basement 1', 'Vehicle entry'),
('11111111-1111-1111-1111-111111111104', 'Parking Gate B', 'Basement 2', 'Vehicle exit'),
('11111111-1111-1111-1111-111111111105', 'Server Room', 'Floor 5', 'High security zone'),
('11111111-1111-1111-1111-111111111106', 'HR Wing', 'Floor 3', 'Access for HR staff'),
('11111111-1111-1111-1111-111111111107', 'Cafeteria', 'Floor 1', 'General access'),
('11111111-1111-1111-1111-111111111108', 'Emergency Exit North', 'Building A', 'Emergency only'),
('11111111-1111-1111-1111-111111111109', 'Emergency Exit South', 'Building A', 'Emergency only'),
('11111111-1111-1111-1111-111111111110', 'Rooftop Garden', 'Roof', 'Recreation area');

-- 2. USERS (profile_photo_url added for everyone)
INSERT INTO users (id, full_name, phone_number, profile_photo_url, contact_email, role, permissions, is_active, employee_id, national_id, is_super_admin, assigned_gate_id, created_by) VALUES
('22222222-2222-2222-2222-222222222201', 'Alice Admin', '555-0101', 'https://placehold.net/4-800x600.png', 'alice@example.com', 'admin', '{"manage_users": true}', TRUE, 'EMP001', 'NAT-001', TRUE, NULL, NULL),
('22222222-2222-2222-2222-222222222202', 'Bob Guard',   '555-0102', 'https://placehold.net/4-800x600.png', 'bob@example.com', 'guard', '{"scan": true}', TRUE, 'EMP002', 'NAT-002', FALSE, '11111111-1111-1111-1111-111111111101', '22222222-2222-2222-2222-222222222201'),
('22222222-2222-2222-2222-222222222203', 'Charlie Guard', '555-0103', 'https://placehold.net/4-800x600.png', 'charlie@example.com', 'guard', '{"scan": true}', TRUE, 'EMP003', 'NAT-003', FALSE, '11111111-1111-1111-1111-111111111102', '22222222-2222-2222-2222-222222222201'),
('22222222-2222-2222-2222-222222222204', 'Diana Employee', '555-0104', 'https://placehold.net/4-800x600.png', 'diana@example.com', 'employee', '{}', TRUE, 'EMP004', 'NAT-004', FALSE, NULL, '22222222-2222-2222-2222-222222222201'),
('22222222-2222-2222-2222-222222222205', 'Evan Employee', '555-0105', 'https://placehold.net/4-800x600.png', 'evan@example.com', 'employee', '{}', TRUE, 'EMP005', 'NAT-005', FALSE, NULL, '22222222-2222-2222-2222-222222222201'),
('22222222-2222-2222-2222-222222222207', 'George Guard',  '555-0107', 'https://placehold.net/4-800x600.png', 'george@example.com', 'guard', '{"scan": true}', TRUE, 'EMP007', 'NAT-007', FALSE, '11111111-1111-1111-1111-111111111103', '22222222-2222-2222-2222-222222222201'),
('22222222-2222-2222-2222-222222222210', 'Jill Inactive', '555-0110', 'https://placehold.net/4-800x600.png', 'jill@example.com', 'employee', '{}', FALSE, 'EMP010', 'NAT-010', FALSE, NULL, '22222222-2222-2222-2222-222222222201'),
('22222222-2222-2222-2222-222222222211', 'Kelly Admin',   '555-0111', 'https://placehold.net/4-800x600.png', 'kelly@example.com', 'admin', '{"manage_users": true}', TRUE, 'EMP011', 'NAT-011', TRUE, NULL, NULL),
('22222222-2222-2222-2222-222222222212', 'Leo Guard',     '555-0112', 'https://placehold.net/4-800x600.png', 'leo@example.com', 'guard', '{"scan": true}', TRUE, 'EMP012', 'NAT-012', FALSE, '11111111-1111-1111-1111-111111111104', '22222222-2222-2222-2222-222222222211'),
('22222222-2222-2222-2222-222222222213', 'Maria Employee', '555-0113', 'https://placehold.net/4-800x600.png', 'maria@example.com', 'employee', '{}', TRUE, 'EMP013', 'NAT-013', FALSE, NULL, '22222222-2222-2222-2222-222222222211');

-- 3. VISITORS (unchanged)
INSERT INTO visitors (id, full_name, phone_number, email, company_name, id_card_number, national_id, is_blacklisted, blacklist_reason) VALUES
('33333333-3333-3333-3333-333333333301', 'Victor Vendor', '555-1001', 'victor@vendor.com', 'Tech Supplies Inc.', 'ID-V-001', 'NAT-V-001', FALSE, NULL),
('33333333-3333-3333-3333-333333333302', 'Sara Supplier', '555-1002', 'sara@logistics.com', 'Fast Logistics', 'ID-V-002', 'NAT-V-002', FALSE, NULL),
('33333333-3333-3333-3333-333333333303', 'Mike Interview', '555-1003', 'mike@gmail.com', 'Self', 'ID-V-003', 'NAT-V-003', FALSE, NULL),
('33333333-3333-3333-3333-333333333304', 'Lisa Consultant', '555-1004', 'lisa@consult.co', 'BizOps', 'ID-V-004', 'NAT-V-004', FALSE, NULL),
('33333333-3333-3333-3333-333333333305', 'Tom Trouble', '555-1005', 'tom@bad.com', 'Prank Corp', 'ID-V-005', 'NAT-V-005', TRUE, 'Repeated pranks and security violations'),
('33333333-3333-3333-3333-333333333306', 'Nina Client', '555-1006', 'nina@client.com', 'Big Client LLC', 'ID-V-006', 'NAT-V-006', FALSE, NULL),
('33333333-3333-3333-3333-333333333307', 'Oscar Auditor', '555-1007', 'oscar@audit.com', 'SecureAudit', 'ID-V-007', 'NAT-V-007', FALSE, NULL),
('33333333-3333-3333-3333-333333333308', 'Paula Partner', '555-1008', 'paula@partner.io', 'Strategic Partners', 'ID-V-008', 'NAT-V-008', FALSE, NULL),
('33333333-3333-3333-3333-333333333309', 'Quincy Guest', '555-1009', 'quincy@guest.com', 'Personal Visit', 'ID-V-009', 'NAT-V-009', FALSE, NULL),
('33333333-3333-3333-3333-333333333310', 'Rachel Rep', '555-1010', 'rachel@sales.com', 'Sales Force', 'ID-V-010', 'NAT-V-010', FALSE, NULL);

-- 4. DEVICES (unchanged)
INSERT INTO devices (id, owner_id, owner_type, device_type, brand, model, serial_number, status, approved_by, created_by) VALUES
('44444444-4444-4444-4444-444444444401', '22222222-2222-2222-2222-222222222204', 'employee', 'Laptop', 'Dell', 'XPS 15', 'SN-DEL-001', 'approved', '22222222-2222-2222-2222-222222222201', '22222222-2222-2222-2222-222222222201'),
('44444444-4444-4444-4444-444444444402', '22222222-2222-2222-2222-222222222205', 'employee', 'Phone', 'Apple', 'iPhone 13', 'SN-IPH-002', 'approved', '22222222-2222-2222-2222-222222222201', '22222222-2222-2222-2222-222222222201'),
('44444444-4444-4444-4444-444444444403', '33333333-3333-3333-3333-333333333301', 'visitor', 'Tablet', 'Samsung', 'Tab S7', 'SN-SAM-003', 'approved', '22222222-2222-2222-2222-222222222202', '22222222-2222-2222-2222-222222222202'),
('44444444-4444-4444-4444-444444444404', '33333333-3333-3333-3333-333333333302', 'visitor', 'Phone', 'Google', 'Pixel 6', 'SN-PIX-004', 'pending_approval', NULL, '22222222-2222-2222-2222-222222222202'),
('44444444-4444-4444-4444-444444444406', '33333333-3333-3333-3333-333333333303', 'visitor', 'Phone', 'OnePlus', '9 Pro', 'SN-ONE-006', 'rejected', NULL, '22222222-2222-2222-2222-222222222203'),
('44444444-4444-4444-4444-444444444408', '33333333-3333-3333-3333-333333333304', 'visitor', 'Laptop', 'Apple', 'MacBook Pro', 'SN-MAC-008', 'approved', '22222222-2222-2222-2222-222222222202', '22222222-2222-2222-2222-222222222202'),
('44444444-4444-4444-4444-444444444409', '22222222-2222-2222-2222-222222222204', 'employee', 'Desktop', 'Custom', 'Gaming PC', 'SN-CUS-009', 'pending_approval', NULL, '22222222-2222-2222-2222-222222222201'),
('44444444-4444-4444-4444-444444444410', '33333333-3333-3333-3333-333333333306', 'visitor', 'Phone', 'Xiaomi', 'Mi 11', 'SN-XIA-010', 'approved', '22222222-2222-2222-2222-222222222203', '22222222-2222-2222-2222-222222222203');

-- 5. VISITS (unchanged)
INSERT INTO visits (id, visitor_id, purpose, valid_from, valid_until, status) VALUES
('55555555-5555-5555-5555-555555555501', '33333333-3333-3333-3333-333333333301', 'Delivery', '2025-04-23 09:00:00+00', '2025-04-23 17:00:00+00', 'active'),
('55555555-5555-5555-5555-555555555502', '33333333-3333-3333-3333-333333333302', 'Pickup', '2025-04-23 10:00:00+00', '2025-04-23 12:00:00+00', 'active'),
('55555555-5555-5555-5555-555555555503', '33333333-3333-3333-3333-333333333303', 'Interview', '2025-04-24 14:00:00+00', '2025-04-24 15:00:00+00', 'scheduled'),
('55555555-5555-5555-5555-555555555504', '33333333-3333-3333-3333-333333333304', 'Consultation', '2025-04-24 09:00:00+00', '2025-04-24 13:00:00+00', 'scheduled'),
('55555555-5555-5555-5555-555555555505', '33333333-3333-3333-3333-333333333305', 'Blocked Visit', '2025-04-22 09:00:00+00', '2025-04-22 10:00:00+00', 'cancelled'),
('55555555-5555-5555-5555-555555555506', '33333333-3333-3333-3333-333333333306', 'Client Meeting', '2025-04-25 11:00:00+00', '2025-04-25 12:00:00+00', 'scheduled'),
('55555555-5555-5555-5555-555555555507', '33333333-3333-3333-3333-333333333307', 'Audit', '2025-04-25 09:00:00+00', '2025-04-25 17:00:00+00', 'scheduled'),
('55555555-5555-5555-5555-555555555508', '33333333-3333-3333-3333-333333333308', 'Partnership Meeting', '2025-04-26 13:00:00+00', '2025-04-26 14:00:00+00', 'scheduled'),
('55555555-5555-5555-5555-555555555509', '33333333-3333-3333-3333-333333333309', 'Friend Visit', '2025-04-26 15:00:00+00', '2025-04-26 16:00:00+00', 'scheduled'),
('55555555-5555-5555-5555-555555555510', '33333333-3333-3333-3333-333333333310', 'Sales Pitch', '2025-04-27 10:00:00+00', '2025-04-27 11:00:00+00', 'scheduled');

-- 6. SCAN EVENTS (unchanged)
INSERT INTO scan_events (id, device_id, user_id, guard_id, gate_id, action, is_successful, failure_reason) VALUES
('66666666-6666-6666-6666-666666666601', '44444444-4444-4444-4444-444444444401', '22222222-2222-2222-2222-222222222204', '22222222-2222-2222-2222-222222222202', '11111111-1111-1111-1111-111111111101', 'entry', TRUE, NULL),
('66666666-6666-6666-6666-666666666602', '44444444-4444-4444-4444-444444444403', NULL, '22222222-2222-2222-2222-222222222202', '11111111-1111-1111-1111-111111111101', 'entry', TRUE, NULL),
('66666666-6666-6666-6666-666666666603', '44444444-4444-4444-4444-444444444404', NULL, '22222222-2222-2222-2222-222222222203', '11111111-1111-1111-1111-111111111102', 'entry', FALSE, 'Device not approved'),
('66666666-6666-6666-6666-666666666604', '44444444-4444-4444-4444-444444444401', '22222222-2222-2222-2222-222222222204', '22222222-2222-2222-2222-222222222202', '11111111-1111-1111-1111-111111111101', 'exit', TRUE, NULL),
('66666666-6666-6666-6666-666666666605', '44444444-4444-4444-4444-444444444402', '22222222-2222-2222-2222-222222222205', '22222222-2222-2222-2222-222222222203', '11111111-1111-1111-1111-111111111102', 'entry', TRUE, NULL),
('66666666-6666-6666-6666-666666666607', '44444444-4444-4444-4444-444444444403', NULL, '22222222-2222-2222-2222-222222222202', '11111111-1111-1111-1111-111111111101', 'exit', TRUE, NULL),
('66666666-6666-6666-6666-666666666609', '44444444-4444-4444-4444-444444444406', NULL, '22222222-2222-2222-2222-222222222202', '11111111-1111-1111-1111-111111111101', 'entry', FALSE, 'Device rejected');

-- 7. ACCOUNTS (unchanged)
INSERT INTO accounts (id, user_id, provider, provider_user_id, email, password_hash) VALUES
('77777777-7777-7777-7777-777777777701', '22222222-2222-2222-2222-222222222201', 'email', 'alice@example.com', 'alice@example.com', '$2a$12$To.7VBCttV/fEAXdiOHSPuYmpnddzewRQ8TioQPpLMg2DMpd78b36'),
('77777777-7777-7777-7777-777777777702', '22222222-2222-2222-2222-222222222202', 'email', 'bob@example.com', 'bob@example.com', '$2a$12$To.7VBCttV/fEAXdiOHSPuYmpnddzewRQ8TioQPpLMg2DMpd78b36'),
('77777777-7777-7777-7777-777777777703', '22222222-2222-2222-2222-222222222203', 'email', 'charlie@example.com', 'charlie@example.com', '$2a$12$To.7VBCttV/fEAXdiOHSPuYmpnddzewRQ8TioQPpLMg2DMpd78b36'),
('77777777-7777-7777-7777-777777777704', '22222222-2222-2222-2222-222222222204', 'email', 'diana@example.com', 'diana@example.com', '$2a$12$To.7VBCttV/fEAXdiOHSPuYmpnddzewRQ8TioQPpLMg2DMpd78b36'),
('77777777-7777-7777-7777-777777777705', '22222222-2222-2222-2222-222222222205', 'email', 'evan@example.com', 'evan@example.com', '$2a$12$To.7VBCttV/fEAXdiOHSPuYmpnddzewRQ8TioQPpLMg2DMpd78b36'),
('77777777-7777-7777-7777-777777777707', '22222222-2222-2222-2222-222222222207', 'email', 'george@example.com', 'george@example.com', '$2a$12$To.7VBCttV/fEAXdiOHSPuYmpnddzewRQ8TioQPpLMg2DMpd78b36'),
('77777777-7777-7777-7777-777777777710', '22222222-2222-2222-2222-222222222210', 'email', 'jill@example.com', 'jill@example.com', '$2a$12$To.7VBCttV/fEAXdiOHSPuYmpnddzewRQ8TioQPpLMg2DMpd78b36'),
('77777777-7777-7777-7777-777777777711', '22222222-2222-2222-2222-222222222211', 'email', 'kelly@example.com', 'kelly@example.com', '$2a$12$To.7VBCttV/fEAXdiOHSPuYmpnddzewRQ8TioQPpLMg2DMpd78b36'),
('77777777-7777-7777-7777-777777777712', '22222222-2222-2222-2222-222222222212', 'email', 'leo@example.com', 'leo@example.com', '$2a$12$To.7VBCttV/fEAXdiOHSPuYmpnddzewRQ8TioQPpLMg2DMpd78b36'),
('77777777-7777-7777-7777-777777777713', '22222222-2222-2222-2222-222222222213', 'email', 'maria@example.com', 'maria@example.com', '$2a$12$To.7VBCttV/fEAXdiOHSPuYmpnddzewRQ8TioQPpLMg2DMpd78b36');

-- 8. PASSWORD RESET TOKENS (unchanged)
INSERT INTO password_reset_tokens (id, user_id, token, expires_at, used_at) VALUES
('88888888-8888-8888-8888-888888888801', '22222222-2222-2222-2222-222222222201', 'token_reset_1', '2025-12-31 23:59:59+00', NULL),
('88888888-8888-8888-8888-888888888802', '22222222-2222-2222-2222-222222222202', 'token_reset_2', '2025-12-31 23:59:59+00', '2025-04-20 10:00:00+00'),
('88888888-8888-8888-8888-888888888803', '22222222-2222-2222-2222-222222222203', 'token_reset_3', '2025-12-31 23:59:59+00', NULL),
('88888888-8888-8888-8888-888888888804', '22222222-2222-2222-2222-222222222204', 'token_reset_4', '2025-12-31 23:59:59+00', NULL),
('88888888-8888-8888-8888-888888888805', '22222222-2222-2222-2222-222222222205', 'token_reset_5', '2025-12-31 23:59:59+00', NULL),
('88888888-8888-8888-8888-888888888807', '22222222-2222-2222-2222-222222222207', 'token_reset_7', '2025-12-31 23:59:59+00', NULL),
('88888888-8888-8888-8888-888888888810', '22222222-2222-2222-2222-222222222210', 'token_reset_10', '2025-12-31 23:59:59+00', NULL),
('88888888-8888-8888-8888-888888888811', '22222222-2222-2222-2222-222222222211', 'token_reset_11', '2025-12-31 23:59:59+00', NULL),
('88888888-8888-8888-8888-888888888812', '22222222-2222-2222-2222-222222222212', 'token_reset_12', '2025-12-31 23:59:59+00', NULL),
('88888888-8888-8888-8888-888888888813', '22222222-2222-2222-2222-222222222213', 'token_reset_13', '2025-12-31 23:59:59+00', NULL);

-- 9. AUDIT LOGS (unchanged)
INSERT INTO audit_logs (id, actor_id, action, target_type, target_id, details) VALUES
('99999999-9999-9999-9999-999999999901', '22222222-2222-2222-2222-222222222201', 'USER_CREATE', 'User', '22222222-2222-2222-2222-222222222202', '{"ip": "192.168.1.10"}'),
('99999999-9999-9999-9999-999999999902', '22222222-2222-2222-2222-222222222201', 'USER_CREATE', 'User', '22222222-2222-2222-2222-222222222203', '{"ip": "192.168.1.10"}'),
('99999999-9999-9999-9999-999999999903', '22222222-2222-2222-2222-222222222201', 'DEVICE_APPROVE', 'Device', '44444444-4444-4444-4444-444444444401', '{"status": "approved"}'),
('99999999-9999-9999-9999-999999999904', '22222222-2222-2222-2222-222222222202', 'SCAN_PERFORM', 'ScanEvent', '66666666-6666-6666-6666-666666666601', '{"result": "success"}'),
('99999999-9999-9999-9999-999999999905', '22222222-2222-2222-2222-222222222201', 'USER_DEACTIVATE', 'User', '22222222-2222-2222-2222-222222222210', '{"reason": "Termination"}'),
('99999999-9999-9999-9999-999999999906', '22222222-2222-2222-2222-222222222201', 'GATE_CREATE', 'Gate', '11111111-1111-1111-1111-111111111101', '{}'),
('99999999-9999-9999-9999-999999999908', '22222222-2222-2222-2222-222222222203', 'DEVICE_REJECT', 'Device', '44444444-4444-4444-4444-444444444406', '{"reason": "Unauthorized device"}'),
('99999999-9999-9999-9999-999999999909', '22222222-2222-2222-2222-222222222201', 'VISITOR_BLACKLIST', 'Visitor', '33333333-3333-3333-3333-333333333305', '{"reason": "Repeated pranks"}'),
('99999999-9999-9999-9999-999999999910', '22222222-2222-2222-2222-222222222201', 'SYSTEM_BACKUP', 'System', NULL, '{"size_gb": 150}'),
('99999999-9999-9999-9999-999999999911', '22222222-2222-2222-2222-222222222211', 'USER_CREATE', 'User', '22222222-2222-2222-2222-222222222212', '{"ip": "192.168.1.10"}'),
('99999999-9999-9999-9999-999999999912', '22222222-2222-2222-2222-222222222211', 'USER_CREATE', 'User', '22222222-2222-2222-2222-222222222213', '{"ip": "192.168.1.10"}');

-- 10. SCHEDULES (new seed data)
INSERT INTO schedules (id, guard_id, gate_id, start_time, end_time, status, created_by) VALUES
('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaa01', '22222222-2222-2222-2222-222222222202', '11111111-1111-1111-1111-111111111101', '2025-05-05 08:00:00+00', '2025-05-05 16:00:00+00', 'active', '22222222-2222-2222-2222-222222222201'),
('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaa02', '22222222-2222-2222-2222-222222222203', '11111111-1111-1111-1111-111111111102', '2025-05-06 08:00:00+00', '2025-05-06 16:00:00+00', 'active', '22222222-2222-2222-2222-222222222211'),
('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaa03', '22222222-2222-2222-2222-222222222207', '11111111-1111-1111-1111-111111111103', '2025-05-07 06:00:00+00', '2025-05-07 14:00:00+00', 'active', '22222222-2222-2222-2222-222222222201'),
('aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaa04', '22222222-2222-2222-2222-222222222212', '11111111-1111-1111-1111-111111111104', '2025-05-08 14:00:00+00', '2025-05-08 22:00:00+00', 'active', '22222222-2222-2222-2222-222222222211');