-- Drop foreign key constraints first (if not cascaded automatically)
ALTER TABLE users                    DROP CONSTRAINT IF EXISTS fk_users_assigned_gate,
                                     DROP CONSTRAINT IF EXISTS fk_users_created_by,
                                     DROP CONSTRAINT IF EXISTS fk_users_updated_by;

ALTER TABLE devices                  DROP CONSTRAINT IF EXISTS fk_devices_approved_by,
                                     DROP CONSTRAINT IF EXISTS fk_devices_created_by,
                                     DROP CONSTRAINT IF EXISTS fk_devices_updated_by;

ALTER TABLE visits                   DROP CONSTRAINT IF EXISTS fk_visits_visitor;

ALTER TABLE scan_events              DROP CONSTRAINT IF EXISTS fk_scan_device,
                                     DROP CONSTRAINT IF EXISTS fk_scan_user,
                                     DROP CONSTRAINT IF EXISTS fk_scan_guard,
                                     DROP CONSTRAINT IF EXISTS fk_scan_gate;

ALTER TABLE accounts                 DROP CONSTRAINT IF EXISTS fk_accounts_user;

ALTER TABLE password_reset_tokens    DROP CONSTRAINT IF EXISTS fk_pwd_user;

ALTER TABLE audit_logs               DROP CONSTRAINT IF EXISTS fk_audit_actor;

-- Drop tables in reverse order of creation
DROP TABLE IF EXISTS audit_logs;
DROP TABLE IF EXISTS password_reset_tokens;
DROP TABLE IF EXISTS accounts;
DROP TABLE IF EXISTS scan_events;
DROP TABLE IF EXISTS visits;
DROP TABLE IF EXISTS visitors;
DROP TABLE IF EXISTS devices;
DROP TABLE IF EXISTS gates;
DROP TABLE IF EXISTS users;

-- Optionally drop the extension if you want to clean completely
-- DROP EXTENSION IF EXISTS "uuid-ossp";