-- ======================================================
-- Complete schema + seed data for CBE Device Entry System
-- ======================================================

-- Drop tables in reverse dependency order (clean slate)
DROP TABLE IF EXISTS audit_logs CASCADE;
DROP TABLE IF EXISTS unauthorized_scans CASCADE;
DROP TABLE IF EXISTS movement_logs CASCADE;
DROP TABLE IF EXISTS devices CASCADE;
DROP TABLE IF EXISTS guards CASCADE;
DROP TABLE IF EXISTS users CASCADE;
DROP TABLE IF EXISTS gates CASCADE;
DROP TABLE IF EXISTS roles CASCADE;

-- ------------------------------------------------------
-- 1. Roles
-- ------------------------------------------------------
CREATE TABLE roles (
    id   SERIAL PRIMARY KEY,
    name VARCHAR(50) UNIQUE NOT NULL
);

-- ------------------------------------------------------
-- 2. Gates
-- ------------------------------------------------------
CREATE TABLE gates (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(100) UNIQUE NOT NULL,
    description TEXT
);

-- ------------------------------------------------------
-- 3. Users (employees, admins, security managers)
-- ------------------------------------------------------
CREATE TABLE users (
    id            SERIAL PRIMARY KEY,
    full_name     VARCHAR(255) NOT NULL,
    email         VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    role_id       INT NOT NULL REFERENCES roles(id) ON DELETE RESTRICT,
    profile_photo TEXT,
    created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at    TIMESTAMP NULL
);

-- ------------------------------------------------------
-- 4. Devices
-- ------------------------------------------------------
CREATE TABLE devices (
    id            SERIAL PRIMARY KEY,
    owner_id      INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    brand         VARCHAR(100) NOT NULL,
    model         VARCHAR(100) NOT NULL,
    serial_number VARCHAR(100) UNIQUE NOT NULL,
    mac_address   VARCHAR(100),
    asset_tag     VARCHAR(100),
    photo_front   TEXT NOT NULL,
    photo_back    TEXT NOT NULL,
    status        VARCHAR(20) DEFAULT 'pending',
    reviewed_by   INT NULL REFERENCES users(id) ON DELETE SET NULL,
    reject_reason TEXT,
    qr_code_data  VARCHAR(255) UNIQUE,
    created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ------------------------------------------------------
-- 5. Guards
-- ------------------------------------------------------
CREATE TABLE guards (
    id            SERIAL PRIMARY KEY,
    guard_ext_id  VARCHAR(50) UNIQUE NOT NULL,
    full_name     VARCHAR(255) NOT NULL,
    phone_number  VARCHAR(20),
    gate_id       INT NULL REFERENCES gates(id) ON DELETE SET NULL,
    profile_photo TEXT,
    is_active     BOOLEAN DEFAULT false,
    created_at    TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ------------------------------------------------------
-- 6. Movement Logs
-- ------------------------------------------------------
CREATE TABLE movement_logs (
    id          SERIAL PRIMARY KEY,
    device_id   INT NOT NULL REFERENCES devices(id) ON DELETE CASCADE,
    employee_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    guard_id    INT NOT NULL REFERENCES guards(id) ON DELETE CASCADE,
    gate_id     INT NOT NULL REFERENCES gates(id) ON DELETE CASCADE,
    action      VARCHAR(10) NOT NULL CHECK (action IN ('IN', 'OUT')),
    timestamp   TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ------------------------------------------------------
-- 7. Unauthorized Scans
-- ------------------------------------------------------
CREATE TABLE unauthorized_scans (
    id             SERIAL PRIMARY KEY,
    guard_id       INT NOT NULL REFERENCES guards(id) ON DELETE CASCADE,
    gate_id        INT NOT NULL REFERENCES gates(id) ON DELETE CASCADE,
    scanned_data   TEXT,
    failure_reason VARCHAR(100),
    timestamp      TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ------------------------------------------------------
-- 8. Audit Logs
-- ------------------------------------------------------
CREATE TABLE audit_logs (
    id         SERIAL PRIMARY KEY,
    user_id    INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    event      VARCHAR(255) NOT NULL,
    target_id  INT,
    details    TEXT,
    ip_address VARCHAR(45),
    timestamp  TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- ======================================================
-- SEED DATA (at least 5 rows per table)
-- ======================================================

-- 1. Roles
INSERT INTO roles (id, name) VALUES
(1, 'admin'),
(2, 'security_manager'),
(3, 'employee'),
(4, 'guard')
ON CONFLICT (id) DO NOTHING;

-- 2. Gates
INSERT INTO gates (id, name, description) VALUES
(1, 'Main Gate East', 'Primary entrance for employees and visitors'),
(2, 'West Gate', 'Service and logistics entrance'),
(3, 'North Gate', 'Staff and VIP access near HQ building'),
(4, 'South Gate', 'Exit only for vehicles'),
(5, 'Data Center Gate', 'Restricted access to server rooms')
ON CONFLICT (id) DO NOTHING;

-- 3. Users (password hash is bcrypt of "password123" for demo)
INSERT INTO users (id, full_name, email, password_hash, role_id, profile_photo, created_at, updated_at) VALUES
(1, 'Bruktawit Mekonnen', 'bruktawit.mekonnen@cbe.com.et', '$2a$10$N9qo8uLOickgx2ZMRZoMy.Mr7G6ZzZzZzZzZzZzZzZzZzZzZzZz', 1, 'https://cbe.com.et/photos/admin1.jpg', '2024-01-15 09:00:00', '2024-01-15 09:00:00'),
(2, 'Tsegaye Wondimu', 'tsegaye.wondimu@cbe.com.et', '$2a$10$N9qo8uLOickgx2ZMRZoMy.Mr7G6ZzZzZzZzZzZzZzZzZzZzZzZz', 2, 'https://cbe.com.et/photos/manager1.jpg', '2024-02-10 10:30:00', '2024-02-10 10:30:00'),
(3, 'Hana Alemu', 'hana.alemu@cbe.com.et', '$2a$10$N9qo8uLOickgx2ZMRZoMy.Mr7G6ZzZzZzZzZzZzZzZzZzZzZzZz', 3, 'https://cbe.com.et/photos/emp1.jpg', '2024-03-05 11:15:00', '2024-03-05 11:15:00'),
(4, 'Dawit Gebremariam', 'dawit.gebremariam@cbe.com.et', '$2a$10$N9qo8uLOickgx2ZMRZoMy.Mr7G6ZzZzZzZzZzZzZzZzZzZzZzZz', 3, 'https://cbe.com.et/photos/emp2.jpg', '2024-03-20 09:45:00', '2024-03-20 09:45:00'),
(5, 'Selam Tesfaye', 'selam.tesfaye@cbe.com.et', '$2a$10$N9qo8uLOickgx2ZMRZoMy.Mr7G6ZzZzZzZzZzZzZzZzZzZzZzZz', 2, 'https://cbe.com.et/photos/manager2.jpg', '2024-04-01 14:00:00', '2024-04-01 14:00:00')
ON CONFLICT (id) DO NOTHING;

-- 4. Devices
INSERT INTO devices (id, owner_id, brand, model, serial_number, mac_address, asset_tag, photo_front, photo_back, status, reviewed_by, reject_reason, qr_code_data, created_at, updated_at) VALUES
(1, 3, 'Apple', 'iPhone 14 Pro', 'SN123456789ABC', 'AA:BB:CC:DD:EE:FF', 'CBE-IT-1001', 'https://cbe.com.et/devices/front/1.jpg', 'https://cbe.com.et/devices/back/1.jpg', 'approved', 2, NULL, 'qr_cbe_dev_1a7b3c9d', '2024-05-10 08:30:00', '2024-05-11 09:20:00'),
(2, 4, 'Samsung', 'Galaxy S23', 'SN987654321XYZ', '11:22:33:44:55:66', 'CBE-IT-1002', 'https://cbe.com.et/devices/front/2.jpg', 'https://cbe.com.et/devices/back/2.jpg', 'approved', 2, NULL, 'qr_cbe_dev_2b8c4d0e', '2024-06-15 14:45:00', '2024-06-16 10:00:00'),
(3, 3, 'Google', 'Pixel 7', 'SN555666777888', NULL, NULL, 'https://cbe.com.et/devices/front/3.jpg', 'https://cbe.com.et/devices/back/3.jpg', 'pending', NULL, NULL, 'qr_cbe_dev_3f5a2e1d', '2024-07-20 11:00:00', '2024-07-20 11:00:00'),
(4, 4, 'OnePlus', '11 5G', 'SN111222333444', '77:88:99:AA:BB:CC', 'CBE-IT-1004', 'https://cbe.com.et/devices/front/4.jpg', 'https://cbe.com.et/devices/back/4.jpg', 'rejected', 5, 'Missing asset tag and unclear back photo', 'qr_cbe_dev_4c6d8e0f', '2024-08-05 09:15:00', '2024-08-06 11:30:00'),
(5, 3, 'Xiaomi', '12 Pro', 'SN999000111222', NULL, 'CBE-IT-1005', 'https://cbe.com.et/devices/front/5.jpg', 'https://cbe.com.et/devices/back/5.jpg', 'approved', 2, NULL, 'qr_cbe_dev_5g7h9i1j', '2024-09-12 13:20:00', '2024-09-13 14:45:00')
ON CONFLICT (id) DO NOTHING;

-- 5. Guards
INSERT INTO guards (id, guard_ext_id, full_name, phone_number, gate_id, profile_photo, is_active, created_at) VALUES
(1, 'G1001', 'Amanuel Tesfaye', '+251911223344', 1, 'https://cbe.com.et/guards/g1001.jpg', true, '2024-01-20 08:00:00'),
(2, 'G1002', 'Meron Haile', '+251922334455', 2, 'https://cbe.com.et/guards/g1002.jpg', true, '2024-02-14 09:30:00'),
(3, 'G1003', 'Henok Desta', '+251933445566', 3, 'https://cbe.com.et/guards/g1003.jpg', true, '2024-03-10 10:15:00'),
(4, 'G1004', 'Eden Berhane', '+251944556677', 4, 'https://cbe.com.et/guards/g1004.jpg', false, '2024-04-05 11:45:00'),
(5, 'G1005', 'Yonas Kebede', '+251955667788', 5, 'https://cbe.com.et/guards/g1005.jpg', true, '2024-05-18 07:30:00')
ON CONFLICT (id) DO NOTHING;

-- 6. Movement Logs
INSERT INTO movement_logs (id, device_id, employee_id, guard_id, gate_id, action, timestamp) VALUES
(1, 1, 3, 1, 1, 'IN', '2024-10-01 08:15:23'),
(2, 2, 4, 2, 2, 'IN', '2024-10-01 09:45:10'),
(3, 1, 3, 1, 1, 'OUT', '2024-10-01 17:30:05'),
(4, 5, 3, 3, 3, 'IN', '2024-10-02 10:00:00'),
(5, 2, 4, 4, 4, 'OUT', '2024-10-02 18:20:42')
ON CONFLICT (id) DO NOTHING;

-- 7. Unauthorized Scans
INSERT INTO unauthorized_scans (id, guard_id, gate_id, scanned_data, failure_reason, timestamp) VALUES
(1, 1, 1, 'qr_cbe_dev_unknown_123', 'QR code not found in system', '2024-10-01 12:34:56'),
(2, 2, 2, 'SN555666777888', 'Device status is pending approval', '2024-10-01 14:22:11'),
(3, 3, 3, 'qr_cbe_dev_4c6d8e0f', 'Device registration rejected', '2024-10-02 09:15:30'),
(4, 1, 1, 'SN000000000', 'Serial number does not match any registered device', '2024-10-02 11:05:22'),
(5, 5, 5, 'qr_cbe_dev_5g7h9i1j', 'Attempted access outside working hours', '2024-10-02 22:45:10')
ON CONFLICT (id) DO NOTHING;

-- 8. Audit Logs
INSERT INTO audit_logs (id, user_id, event, target_id, details, ip_address, timestamp) VALUES
(1, 2, 'Device Approval', 1, 'Approved device iPhone 14 Pro for Hana Alemu', '192.168.1.101', '2024-05-11 09:20:00'),
(2, 5, 'Device Rejection', 4, 'Rejected OnePlus 11 due to missing asset tag and unclear back photo', '192.168.1.105', '2024-08-06 11:30:00'),
(3, 2, 'User Update', 4, 'Changed role from employee to security_manager for Dawit Gebremariam', '192.168.1.102', '2024-09-01 15:45:00'),
(4, 1, 'Guard Activation', 4, 'Deactivated guard Eden Berhane (G1004) due to policy violation', '192.168.1.100', '2024-10-01 07:00:00'),
(5, 2, 'QR Regeneration', 3, 'Regenerated QR code for pending device Pixel 7 (owner Hana Alemu)', '192.168.1.103', '2024-10-02 13:10:00')
ON CONFLICT (id) DO NOTHING;

-- Optional: Reset sequences after manual ID inserts
SELECT setval('roles_id_seq', COALESCE((SELECT MAX(id) FROM roles), 1));
SELECT setval('gates_id_seq', COALESCE((SELECT MAX(id) FROM gates), 1));
SELECT setval('users_id_seq', COALESCE((SELECT MAX(id) FROM users), 1));
SELECT setval('devices_id_seq', COALESCE((SELECT MAX(id) FROM devices), 1));
SELECT setval('guards_id_seq', COALESCE((SELECT MAX(id) FROM guards), 1));
SELECT setval('movement_logs_id_seq', COALESCE((SELECT MAX(id) FROM movement_logs), 1));
SELECT setval('unauthorized_scans_id_seq', COALESCE((SELECT MAX(id) FROM unauthorized_scans), 1));
SELECT setval('audit_logs_id_seq', COALESCE((SELECT MAX(id) FROM audit_logs), 1));