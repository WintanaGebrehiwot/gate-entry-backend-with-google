# Gate Entry Backend (Docker Setup)

<nav>  
  <a href="#overview">Overview</a> ·  
  <a href="#quick-start-recommended">Quick Start</a> ·  
  <a href="#alternative-manual-run">Alternative (Manual Run)</a> ·  
  <a href="#inspect-the-database">Inspect the Database</a> ·  
  <a href="#services">Services</a> ·  
  <a href="#project-structure">Project Structure</a> ·  
  <a href="#how-it-works-runsh">How It Works (run.sh)</a> ·  
  <a href="#environment-variables-backend">Environment Variables</a> ·  
  <a href="#authentication--important-for-frontend">Authentication – Important for Frontend</a> ·  
  <a href="#notes-for-frontend-team">Notes for Frontend Team</a> ·  
  <a href="#health-check">Health Check</a> ·  
  <a href="#stopping-the-system">Stopping the System</a> ·  
  <a href="#troubleshooting">Troubleshooting</a> ·  
  <a href="#api-documentation-swagger-ui">API Documentation (Swagger UI)</a> ·  
  <a href="#authentication-for-protected-apis">Authentication for Protected APIs</a> ·  
  <a href="#default-user-password">Default User Password</a> ·  
  <a href="#test-user-accounts">Test User Accounts</a> ·  
  <a href="#key-features">Key Features</a> ·  
  <a href="#permission-matrix-updated">Permission Matrix (Updated)</a> ·  
  <a href="#swagger-ui-demonstration-guide">Swagger UI Demonstration Guide</a>  
</nav>

---

<a id="overview"></a>
## 📦 Overview

This package contains the backend service for the Gate Entry system, fully containerized using Docker.

It includes:

- Backend API (prebuilt Docker image)
- PostgreSQL database
- Database migrations

### ✨ Latest Features (v2)

- **Guard Scheduling** – assign guards to gates with shift dates and statuses.
- **RBAC & Permissions** – fine‑grained admin permissions, super‑admin concept.
- **Strict Role Enforcement** – only `employee`, `admin`, and `guard` roles are allowed.
- **Cross‑table Uniqueness** – email, phone, and national ID are unique across both employees and visitors.
- **Refactored Types** – shared request/response structs, enums, and constants now live in `/types`.

---

<a id="quick-start-recommended"></a>
## 🚀 Quick Start (Recommended)

### 1. Prerequisites

Make sure you have installed:

- Docker
- Docker Compose

### 2. Run the System

From the project root folder, run:

```bash
./run.sh
```

> **What this does:**
> - Stops any running containers (`docker compose down`)
> - Removes the old backend image
> - Loads the latest `.tar` Docker image
> - Starts the database, runs migrations, and launches the API

---

<a id="alternative-manual-run"></a>
### 🟢 Alternative (Manual Run)

If you prefer to run without the script:

```bash
docker compose down      # clean up previous state
docker compose up -d     # start everything fresh
```

---

<a id="inspect-the-database"></a>
## 🗄️ Inspect the Database

To see all tables and their row counts:

```bash
./db-inspect.sh
```

This connects to the running `gate_entry_db` container and displays a table of:

- Table names
- Approximate (or exact) row counts

Useful for verifying that seeds or migrations worked correctly.

---

<a id="services"></a>
## 🌐 Services

### Backend API

- **URL:** http://localhost:8080

### PostgreSQL Database

- **Host:** `localhost`
- **Port:** `4555` (mapped from container’s `5432`)
- **Database:** `gate_entry_db`
- **User:** `admin`
- **Password:** `gate_password_123`

---

<a id="project-structure"></a>
## 📁 Project Structure

```
.
├── docker-compose.yml
├── run.sh
├── db-inspect.sh
├── migrations/
├── types/               # shared Go types (roles, permissions, request/response structs)
├── gate-api-*.tar
└── README.md
```

---

<a id="how-it-works-runsh"></a>
## 🔄 How It Works (run.sh)

1. Finds the newest `gate-api-*.tar` file in the current directory.
2. Stops and removes existing containers (`docker compose down`).
3. Removes the old backend image (if present).
4. Loads the new image from the `.tar` file into Docker.
5. Starts all services via `docker compose up -d`.

---

<a id="environment-variables-backend"></a>
## ⚙️ Environment Variables (Backend)

The backend uses:

- `DATABASE_URL`
- `JWT_SECRET`
- `PORT`
- `ACCESS_TOKEN_EXPIRY_MIN` (default: 15 minutes)
- `REFRESH_TOKEN_EXPIRY_DAY` (default: 30 days)

These are already configured in `docker-compose.yml`. You can override them in a `.env` file if needed.

---

<a id="authentication--important-for-frontend"></a>
## 🔐 Authentication – Important for Frontend

The backend uses a **two‑token** system:

- **Access token** – short‑lived (default 15 minutes).
- **Refresh token** – long‑lived (default 30 days).

Both tokens are returned in the **JSON response body** of the login request.

### For all clients (web, mobile, API)

1. **Login**  
   `POST /auth/login` with credentials.  
   Response example:
   ```json
   {
     "success": true,
     "message": "Login successful",
     "data": {
       "access_token": "...",
       "refresh_token": "...",
       "user": { ... },
       "expires_at": 1714501234
     }
   }
   ```
   - Store the `access_token` **in memory** (never in localStorage / cookies).
   - Store the `refresh_token` **securely**:
     - **Mobile apps** – use the platform’s secure storage (Android Keystore, iOS Keychain).
     - **Web / SPA** – keep it in memory alongside the access token, or in a `localStorage` if absolutely necessary (though in‑memory is preferred for security).

2. **Access protected endpoints**  
   Send the `access_token` in the `Authorization` header:  
   `Authorization: Bearer <access_token>`

3. **Refresh the access token**  
   When the access token expires, call `POST /auth/refresh` with the refresh token in the body:
   ```json
   {
     "refresh_token": "your_refresh_token"
   }
   ```
   The server will:
   - Invalidate the old refresh token (rotation).
   - Return a **new** `access_token` **and** a **new** `refresh_token`.
   - You must **replace** both tokens in your storage with the new ones.

   > The old refresh token becomes invalid immediately after rotation.

4. **Logout**  
   Call `POST /auth/logout` with the refresh token in the body:
   ```json
   {
     "refresh_token": "your_refresh_token"
   }
   ```
   The server will revoke that refresh token permanently.

---

<a id="notes-for-frontend-team"></a>
## 📌 Notes for Frontend Team

- The backend is treated as a **black box** – you only interact via its API.
- Make sure the backend is running before starting frontend development.
- API base URL: `http://localhost:8080`
- **Never store the access token in cookies or localStorage** – keep it in memory only (e.g., a variable in state management). The refresh token may be stored securely (e.g., `localStorage` for SPAs, secure storage for mobile) but be aware of XSS risks in SPAs.
- The refresh token is **rotated every time** you refresh the access token – always store the new one.
- New endpoints for **schedules** and **permissions** are available – see the updated Permission Matrix.
- All **user roles** are now strictly validated: only `employee`, `admin`, and `guard` are allowed.
- **Cross‑table uniqueness** is enforced for email, phone, and national ID – a visitor cannot have the same email/phone/national ID as an employee, and vice versa.

---

<a id="health-check"></a>
## 🧪 Health Check

Verify everything is running:

```bash
docker ps
```

You should see:

- `gate_entry_db` (healthy)
- `gate_entry_app` (running)
- `gate_entry_migrate` (exited – this is normal after migrations finish)
- `gate_entry_seed` (exited – if seeding is part of your setup)

---

<a id="stopping-the-system"></a>
## 🛑 Stopping the System

```bash
docker compose down
```

To **remove volumes** (reset database completely):

```bash
docker compose down -v
```

---

<a id="troubleshooting"></a>
## ❗ Troubleshooting

### Containers not starting

Check logs for a specific container:

```bash
docker logs <container_name>
```

### “Port already in use”

Stop the process using port `8080` or `4555`, or change the port mapping in `docker-compose.yml`.

### Database connection errors

Ensure the database container is healthy:

```bash
docker exec -it gate_entry_db pg_isready -U admin
```

---

## ✅ Done

Once running, the frontend can start integrating with:

```
http://localhost:8080
```

---

<a id="api-documentation-swagger-ui"></a>
# API Documentation (Swagger UI)

The frontend team can access and test all available APIs using the Swagger UI below:

```
http://localhost:8080/swagger/index.html#/
```

---

<a id="authentication-for-protected-apis"></a>
## Authentication for Protected APIs

Some endpoints require authentication.

To access protected APIs:

1. Use the **Login API** to obtain an access token (and a refresh token, which you keep for later refreshing).
2. Open Swagger UI and click the **Authorize** button (top-right corner).
3. Paste the `access_token` using the format below:

   ```
   Bearer <access_token>
   ```

   > ⚠️ Important: Include a space between `Bearer` and the token.

4. Click **Authorize**.
5. You can now test authenticated endpoints.  
   *To test `/auth/refresh` or `/auth/logout`, you must manually copy the `refresh_token` from the login response and put it into the request body.*

---

## Example

### Token Returned from Login API

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "a1b2c3d4e5f6...",
  ...
}
```

### Value to Paste in Swagger Authorize Field

```
Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

---

<a id="default-user-password"></a>
## Default User Password

For development and testing purposes, all user accounts currently use the following default password:

```
Hello@123456
```

> ⚠️ Please use this password when logging in with any existing test or seeded user account.

---

<a id="test-user-accounts"></a>
# Test User Accounts

All test accounts use the same default password:

```
Hello@123456
```

---

## Admin Accounts

| User        | Email               | Super Admin | Permissions | Status |
| ----------- | ------------------- | ----------- | ----------- | ------ |
| Alice Admin | `alice@example.com` | ✅          | Full system | Active |
| Kelly Admin | `kelly@example.com` | ✅          | Full system | Active |

---

## Guard Accounts

| User          | Email                 | Assigned Gate | Status |
| ------------- | --------------------- | ------------- | ------ |
| Bob Guard     | `bob@example.com`     | Main Entrance | Active |
| Charlie Guard | `charlie@example.com` | Back Gate     | Active |
| George Guard  | `george@example.com`  | Parking Gate A| Active |
| Leo Guard     | `leo@example.com`     | Parking Gate B| Active |

---

## Employee Accounts

| User           | Email               | Status   |
| -------------- | ------------------- | -------- |
| Diana Employee | `diana@example.com` | Active   |
| Evan Employee  | `evan@example.com`  | Active   |
| Maria Employee | `maria@example.com` | Active   |
| Jill Inactive  | `jill@example.com`  | Inactive |

---

<a id="key-features"></a>
# Key Features

## 🔒 Strict Role Validation

Only three roles are accepted by the system: `employee`, `admin`, and `guard`. Any other value will be rejected with a validation error. This applies to user creation, promotion, and updates.

## 🚦 Cross‑table Uniqueness

The following fields are unique across both the `users` (employees) and `visitors` tables:

- Email address
- Phone number
- National ID

This prevents a visitor from having the same email, phone, or national ID as an existing employee, and vice versa. Attempting to duplicate any of these will result in a `409 Conflict` error.

## 🛡️ Role‑Based Access Control (RBAC) & Permissions

Admins can be assigned fine‑grained permissions:

- `manage_users` – create, update, deactivate, and promote users
- `manage_schedules` – create and manage guard schedules
- `manage_visitors` – blacklist visitors
- `view_reports` – view dashboard statistics
- `manage_devices` – approve/reject devices
- `manage_gates` – create, edit, or delete gates
- `manage_audit_logs` – view audit logs

**Super admins** (Alice and Kelly) have **all** permissions automatically and can grant or revoke permissions for other admin users.

Permission endpoints:

- `GET /api/v1/users/:id/permissions` – view a user’s permissions
- `PUT /api/v1/users/:id/permissions` – update a user’s permissions (super admin only)

## 📅 Guard Scheduling

Admins with the `manage_schedules` permission can assign guards to gates with a date/time shift. Schedules have a status of `active`, `completed`, or `cancelled`.

Endpoints:

- `GET    /api/v1/schedules` – list all schedules (filterable by guard, gate, date, status)
- `POST   /api/v1/schedules` – create a new schedule (requires `manage_schedules`)
- `GET    /api/v1/schedules/:id` – view a single schedule
- `PATCH  /api/v1/schedules/:id` – update a schedule (change time, status)
- `DELETE /api/v1/schedules/:id` – delete a schedule

Guards can view their own schedules at:  
`GET /api/v1/guards/me/schedules`

---

<a id="permission-matrix-updated"></a>
# Permission Matrix (Updated)

## 1. Public Endpoints (no authentication required)

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/health` | GET | Health check |
| `/auth/register` | POST | Self‑registration |
| `/auth/login` | POST | Login (returns access & refresh tokens) |
| `/auth/refresh` | POST | Refresh access & refresh tokens (requires refresh token in body) |
| `/auth/logout` | POST | Logout (revokes the provided refresh token) |
| `/auth/forgot-password` | POST | Request password reset (stub) |
| `/auth/reset-password` | POST | Reset password (stub) |

---

## 2. Admin Users (Role: `admin`)

Admins have full system control. **Super admins** bypass all permission checks.

| Endpoint | Method | Access | Description |
|----------|--------|--------|-------------|
| `/users/me` | GET, PUT, PATCH | Authenticated | Manage own profile |
| `/users/me/devices` | GET | Authenticated | View own devices |
| `/users` | GET, POST | Admin only | List/create users |
| `/users/:id` | GET, PUT, PATCH | Admin only | Manage any user |
| `/users/:id/promote` | POST | Admin only | Change user role |
| `/users/:id/deactivate` | POST | Admin only | Deactivate user |
| `/users/:id/permissions` | GET, PUT | Admin only (PUT: super admin) | View/update user permissions |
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
| `/guards/me/schedules` | GET | Guard | Own schedules |
| `/schedules` | GET, POST | Permission `manage_schedules` | List/create schedules |
| `/schedules/:id` | GET, PATCH, DELETE | Permission `manage_schedules` | Manage schedule |
| `/dashboard/stats` | GET | Admin only | System statistics |
| `/dashboard/recent-scans` | GET | Admin only | Recent scans |
| `/audit-logs` | GET | Admin only | View audit trail |
| `/audit-logs/:id` | GET | Admin only | View audit entry |

---

## 3. Employee Users (Role: `employee`)

Employees manage only their own profile and devices.

| Endpoint | Method | Access | Description |
|----------|--------|--------|-------------|
| `/users/me` | GET, PUT, PATCH | Authenticated | Own profile |
| `/users/me/devices` | GET | Authenticated | Own devices |
| `/devices` | POST | Authenticated | Register device |
| `/devices/:id` | GET, PATCH | Owner only | View/update own device |
| `/gates` | GET | Authenticated | View gates |
| `/gates/:id` | GET | Authenticated | View gate |
| `/scan-events` | GET | Authenticated | (Limited view) |

**Employees cannot access visitor or visit endpoints.**

---

## 4. Guard Users (Role: `guard`)

Guards manage visitors, visits, process scans, and view their schedules.

| Endpoint | Method | Access | Description |
|----------|--------|--------|-------------|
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
| `/guards/me/schedules` | GET | Guard | Own schedules |
| `/devices` | GET | Authenticated | View devices (for verification) |
| `/gates` | GET | Authenticated | View gates |

**Guards cannot perform admin actions (user management, device approval, blacklisting, dashboard, audit logs).**

---

## 5. System (Backend Automated Actions)

| Action | Trigger | Description |
|--------|---------|-------------|
| **Generate QR Token** | Device registration | Creates unique QR token for new device |
| **Send QR/PIN Notification** | Visit creation or credential resend | (Stubbed) Sends email/SMS with access credentials |
| **Password Reset Email** | Forgot password request | (Stubbed) Sends email with reset token |
| **Audit Logging** | Admin actions (approve/reject device, blacklist, promote, extend visit, change permissions, schedule CRUD) | Records who did what and when |
| **Scan Event Recording** | Every `/scan` request | Logs attempt outcome with device, user, guard, gate, timestamp |
| **Sticker Generation** | `/devices/:id/sticker` | Returns printable sticker HTML/PDF |
| **JWT Validation** | Every protected request | Validates access token and injects user context |
| **Schedule Management** | CRUD on `/schedules` | Fully manual (no automatic shift assignment yet) |

---

<a id="swagger-ui-demonstration-guide"></a>
# 🧪 Swagger UI Demonstration Guide

Follow these steps to test the new features directly from the Swagger UI at  
`http://localhost:8080/swagger/index.html#/`.

### 🔑 1. Authorize in Swagger

Before any protected request, you need a token.

1. Expand the **Auth** section, click `POST /auth/login` → **Try it out**.
2. Use the default credentials (e.g., `alice@example.com` / `Hello@123456`) and **Execute**.
3. Copy the `access_token` from the response.
4. Click the **Authorize** button (top‑right), paste `Bearer <access_token>` (with space), and click **Authorize**.

Now all endpoints will automatically include the `Authorization` header.

---

### 👑 2. Create a New Admin with Specific Permissions

*Only a super admin (Alice or Kelly) can create another admin and set permissions.*

1. **Create the admin user**  
   → `POST /api/v1/users` (Users section)  
   **Request body:**
   ```json
   {
     "full_name": "Peter Admin",
     "email": "peter@example.com",
     "password": "Hello@123456",
     "phone_number": "555-3000",
     "employee_id": "EMP200",
     "role": "admin"
   }
   ```
   Copy the `id` of the newly created user from the response.

2. **Set his fine‑grained permissions** (super admin only)  
   → `PUT /api/v1/users/{id}/permissions`  
   Replace `{id}` with Peter’s UUID.  
   **Request body:**
   ```json
   {
     "permissions": {
       "manage_visitors": true,
       "view_reports": true
     }
   }
   ```
   Peter can now manage visitors and view the dashboard, but nothing else.

---

### ⬆️ 3. Promote an Employee to Guard

1. → `POST /api/v1/users/{id}/promote` (Users section)  
   Replace `{id}` with an employee’s UUID (e.g., Diana Employee).
2. **Request body:**
   ```json
   { "role": "guard" }
   ```
   The audit log will record the change automatically.

---

### 👮 4. Add a Guard and Schedule Them

1. **Create a guard user**  
   → `POST /api/v1/users`  
   **Request body:**
   ```json
   {
     "full_name": "Sam Guard",
     "email": "sam@example.com",
     "password": "Hello@123456",
     "phone_number": "555-4000",
     "employee_id": "EMP300",
     "role": "guard"
   }
   ```
   Copy the `id` of the created guard.

2. **List gates to get a gate ID**  
   → `GET /api/v1/gates` → Execute.  
   Pick a gate, e.g. the UUID of “Main Entrance”.

3. **Assign a schedule**  
   → `POST /api/v1/schedules` (Schedules section)  
   **Request body:**
   ```json
   {
     "guard_id": "<guard_uuid>",
     "gate_id": "<gate_uuid>",
     "start_time": "2025-05-12T08:00:00Z",
     "end_time": "2025-05-12T16:00:00Z",
     "status": "active"
   }
   ```
   The schedule now appears in the list and in the guard’s own view.

---

### 🙋‍♂️ 5. Update Your Own Profile

1. → `PATCH /api/v1/users/me`  
   **Example body** (change phone number and photo):
   ```json
   {
     "phone_number": "555-9999",
     "profile_photo_url": "https://example.com/photo.jpg"
   }
   ```
   You can also include `"password": "NewStrongPass123"` to change your password.

---

### 📱 6. Register a Device

1. → `POST /api/v1/devices`  
   As an employee, you don’t need to specify `owner_id` – it’s inferred from your token.
   **Request body:**
   ```json
   {
     "device_type": "Laptop",
     "brand": "Lenovo",
     "model": "ThinkPad X1",
     "serial_number": "SN-LEN-999"
   }
   ```
   The device will be created with status `pending_approval`. An admin must later approve it via  
   `POST /api/v1/devices/{id}/approve`.

---

### 🔄 7. Change a User’s Role

1. → `POST /api/v1/users/{id}/promote`  
   Replace `{id}` with any user UUID.  
   Allowed roles are only `employee`, `admin`, `guard`.

---

### 🛡️ 8. Update Permissions for an Admin

1. → `PUT /api/v1/users/{id}/permissions`  
   Only a super admin can grant the `super_admin` permission; otherwise admins with `manage_users` can assign normal permissions.  
   **Example:**
   ```json
   {
     "permissions": {
       "manage_users": true,
       "manage_schedules": true,
       "manage_visitors": true,
       "view_reports": true
     }
   }
   ```

---

### 📅 9. List and Filter Guard Schedules

1. **List all schedules**  
   → `GET /api/v1/schedules` – no parameters needed.

2. **Filter by guard**  
   → `GET /api/v1/schedules?guard_id=<guard_uuid>` (fill the `guard_id` query param)

3. **Filter by date range**  
   → `GET /api/v1/schedules?start_time=2025-05-01T00:00:00Z&end_time=2025-05-31T23:59:59Z`

---

### 👀 10. Guard Views Own Schedule

1. Log in as a guard (e.g., Bob Guard).  
   Authorize with his token.  
   → `GET /api/v1/guards/me/schedules` – automatically returns his own shifts.

---

### 🔁 11. Cross‑table Uniqueness Test

1. Try to register a visitor with the same email/phone/national ID as an existing employee.  
   → `POST /api/v1/visitors` (Visitors section)  
   **Example body** (should fail):
   ```json
   {
     "full_name": "Visitor Alice",
     "email": "alice@example.com",
     "phone_number": "555-0101",
     "national_id": "NAT-001"
   }
   ```
   The server responds with `409 Conflict` and a clear error message.

---

### 🔓 12. Process a Gate Scan

1. → `POST /api/v1/scan`  
   **Request body:**
   ```json
   {
     "device_qr_token": "<some_valid_qr_token>",
     "gate_id": "<gate_uuid>"
   }
   ```
   The response shows whether access was granted and the device details.

---

**All endpoints are fully documented in Swagger** – you can see required parameters, response models, and error codes directly in the UI. Use the **Try it out** button for each endpoint; the authorization token is automatically attached once you’ve logged in.

---

Happy coding!