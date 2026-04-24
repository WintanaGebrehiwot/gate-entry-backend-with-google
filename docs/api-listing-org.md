Based on the updated code with role restrictions applied, here's the revised permission matrix.

---

## 1. Admin Users (Role: `admin`)

Admins have full system control.

| Endpoint | Method | Access | Description |
|----------|--------|--------|-------------|
| `/auth/*` | POST | Public | Register, login, password reset |
| `/users/me` | GET, PUT, PATCH | Authenticated | Manage own profile |
| `/users/me/devices` | GET | Authenticated | View own devices |
| `/users` | GET, POST | Admin only | List/create users |
| `/users/:id` | GET, PUT, PATCH | Admin only | Manage any user |
| `/users/:id/promote` | POST | Admin only | Change user role |
| `/users/:id/deactivate` | POST | Admin only | Deactivate user |
| `/gates` | GET, POST | Admin (POST), All (GET) | List/create gates |
| `/gates/:id` | GET, PUT, PATCH, DELETE | Admin (write), All (GET) | Manage gate |
| `/devices` | GET, POST | Authenticated | List/register devices |
| `/devices/pending` | GET | Admin, security_manager | View pending approvals |
| `/devices/:id` | GET, PUT, PATCH | Admin (PUT), Owner/Admin (GET/PATCH) | Manage device |
| `/devices/:id/approve` | POST | Admin, security_manager | Approve device |
| `/devices/:id/reject` | POST | Admin, security_manager | Reject device |
| `/devices/:id/sticker` | GET | Admin only | Generate sticker |
| `/visitors` | GET, POST | Guard, Admin | List/register visitors |
| `/visitors/:id` | GET, PUT, PATCH | Guard, Admin | Manage visitor |
| `/visitors/:id/blacklist` | POST | Admin, security_manager | Blacklist visitor |
| `/visits` | GET, POST | Guard, Admin | List/create visits |
| `/visits/:id` | GET | Guard, Admin | View visit |
| `/visits/:id/send-credentials` | POST | Guard, Admin | Resend QR/PIN |
| `/visits/:id/extend` | PATCH | Guard, Admin | Extend visit |
| `/scan` | POST | Guard, Admin | Process gate scan |
| `/scan-events` | GET | Authenticated | View scan logs |
| `/scan-events/:id` | GET | Authenticated | View single scan |
| `/guards/me/scans` | GET | Guard, Admin | Own daily scans |
| `/dashboard/stats` | GET | Admin only | System statistics |
| `/dashboard/recent-scans` | GET | Admin only | Recent scans |
| `/audit-logs` | GET | Admin only | View audit trail |
| `/audit-logs/:id` | GET | Admin only | View audit entry |

---

## 2. Employee Users (Role: `employee`)

Employees manage only their own profile and devices.

| Endpoint | Method | Access | Description |
|----------|--------|--------|-------------|
| `/auth/register` | POST | Public | Self-registration |
| `/auth/login` | POST | Public | Login |
| `/auth/forgot-password` | POST | Public | Request reset |
| `/auth/reset-password` | POST | Public | Reset password |
| `/users/me` | GET, PUT, PATCH | Authenticated | Own profile |
| `/users/me/devices` | GET | Authenticated | Own devices |
| `/devices` | POST | Authenticated | Register device |
| `/devices/:id` | GET, PATCH | Owner only | View/update own device |
| `/gates` | GET | Authenticated | View gates |
| `/gates/:id` | GET | Authenticated | View gate |
| `/scan-events` | GET | Authenticated | (Limited view) |

**Employees cannot access visitor or visit endpoints.**

---

## 3. Guard Users (Role: `guard`)

Guards manage visitors, visits, and process scans.

| Endpoint | Method | Access | Description |
|----------|--------|--------|-------------|
| `/auth/login` | POST | Public | Login |
| `/auth/forgot-password` | POST | Public | Request reset |
| `/auth/reset-password` | POST | Public | Reset password |
| `/users/me` | GET, PUT, PATCH | Authenticated | Own profile |
| `/visitors` | GET, POST | Guard, Admin | List/register visitors |
| `/visitors/:id` | GET, PUT, PATCH | Guard, Admin | Manage visitor |
| `/visits` | GET, POST | Guard, Admin | List/create visits |
| `/visits/:id` | GET | Guard, Admin | View visit |
| `/visits/:id/send-credentials` | POST | Guard, Admin | Resend QR/PIN |
| `/visits/:id/extend` | PATCH | Guard, Admin | Extend visit |
| `/scan` | POST | Guard, Admin | Process scan |
| `/scan-events` | GET | Authenticated | View scan logs |
| `/scan-events/:id` | GET | Authenticated | View single scan |
| `/guards/me/scans` | GET | Guard, Admin | Own daily scans |
| `/devices` | GET | Authenticated | View devices (for verification) |
| `/gates` | GET | Authenticated | View gates |

**Guards cannot perform admin actions (user management, device approval, blacklisting, dashboard, audit logs).**

---

## 4. System (Backend Automated Actions)

| Action | Trigger | Description |
|--------|---------|-------------|
| **Generate QR Token** | Device registration | Creates unique QR token for new device |
| **Send QR/PIN Notification** | Visit creation or credential resend | (Stubbed) Sends email/SMS with access credentials |
| **Password Reset Email** | Forgot password request | (Stubbed) Sends email with reset token |
| **Audit Logging** | Admin actions (approve/reject device, blacklist, promote, extend visit) | Records who did what and when |
| **Scan Event Recording** | Every `/scan` request | Logs attempt outcome with device, user, guard, gate, timestamp |
| **Sticker Generation** | `/devices/:id/sticker` | Returns printable sticker HTML/PDF |
| **JWT Validation** | Every protected request | Validates token and injects user context |

---

## 5. All Authenticated Users (Common Endpoints)

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/health` | GET | Public health check |
| `/users/me` | GET, PUT, PATCH | Manage own profile |
| `/users/me/devices` | GET | List own devices |
| `/gates` | GET | View gates |
| `/gates/:id` | GET | View single gate |
| `/devices` | GET | List devices (employees see own only, guards see all for scanning context) |
| `/devices/:id` | GET | View a device (restricted to owner or admin) |
| `/scan-events` | GET | View scan history (may be filtered by role) |
| `/scan-events/:id` | GET | View single scan event |

---

**Key Changes from Previous Version:**
- Visitor and visit endpoints are now **exclusively accessible to guards and admins**.
- Employees cannot view or manage visitor/visit data.
- The route groups in `main.go` enforce these restrictions via `RequireRole` middleware.