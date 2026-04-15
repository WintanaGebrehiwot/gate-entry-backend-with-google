Great! Here's a complete list of API endpoints you can test with Postman. The base URL is `http://localhost:8080`.

---

## 🌐 Base URL

```
http://localhost:8080
```

---

## 🔓 Public Endpoints (No Authentication Required)

### 1. Health Check

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/` | Simple health check, returns API status |

**Example Response:**
```json
{
  "message": "Gate Access Control API is running",
  "status": "success",
  "database": "connected"
}
```

---

### 2. Register New Employee

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/auth/register` | Create a new user with role "employee" |

**Request Body (JSON):**
```json
{
  "full_name": "John Doe",
  "email": "john.doe@company.com",
  "password": "securePass123",
  "phone_number": "+1234567890",
  "employee_id": "EMP001"
}
```

**Example Success Response (201 Created):**
```json
{
  "message": "Registration successful",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "full_name": "John Doe",
    "email": "john.doe@company.com",
    "role": "employee",
    "employee_id": "EMP001"
  }
}
```

---

### 3. Login

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/auth/login` | Authenticate user and receive JWT token |

**Request Body (JSON):**
```json
{
  "email": "john.doe@company.com",
  "password": "securePass123"
}
```

**Example Success Response (200 OK):**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "full_name": "John Doe",
    "email": "john.doe@company.com",
    "role": "employee",
    "employee_id": "EMP001"
  },
  "expires_at": 1713409200
}
```

---

### 4. Forgot / Reset Password (Stubs)

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/auth/forgot-password` | Initiate password reset (not implemented yet) |
| `POST` | `/auth/reset-password` | Reset password with token (not implemented yet) |

These will return `501 Not Implemented`.

---

## 🔒 Protected Endpoints (Require Authentication)

**All endpoints under `/api/v1` require a valid JWT token.**

Add an **Authorization** header with value:  
`Bearer <your_token_here>`

---

### Users

| Method | Endpoint | Description | Access |
|--------|----------|-------------|--------|
| `GET` | `/api/v1/users/me` | Get current user profile | Any authenticated |
| `PUT` | `/api/v1/users/me` | Update current user profile | Any authenticated |
| `GET` | `/api/v1/users` | List all users | Admin only |
| `POST` | `/api/v1/users` | Create a new user | Admin only |

**Update Profile Example (`PUT /api/v1/users/me`):**
```json
{
  "full_name": "John Updated",
  "phone_number": "+9876543210",
  "profile_photo_url": "https://example.com/photo.jpg"
}
```

---

### Gates

| Method | Endpoint | Description | Access |
|--------|----------|-------------|--------|
| `GET` | `/api/v1/gates` | List all gates | Any authenticated |
| `POST` | `/api/v1/gates` | Create a new gate | Admin only |
| `GET` | `/api/v1/gates/:id` | Get gate by ID | Any authenticated |
| `PUT` | `/api/v1/gates/:id` | Update gate | Admin only |
| `DELETE` | `/api/v1/gates/:id` | Delete gate | Admin only |

**Create Gate Example (`POST /api/v1/gates`):**
```json
{
  "gate_name": "Main Entrance",
  "location": "North Wing",
  "description": "Main employee entrance"
}
```

---

### Devices

| Method | Endpoint | Description | Access |
|--------|----------|-------------|--------|
| `GET` | `/api/v1/devices` | List devices (query: `?status=pending`) | Any authenticated |
| `POST` | `/api/v1/devices` | Register a new device | Any authenticated |
| `GET` | `/api/v1/devices/:id` | Get device details | Any authenticated |
| `PUT` | `/api/v1/devices/:id` | Update device info | Any authenticated |
| `POST` | `/api/v1/devices/:id/approve` | Approve a device | Admin / Security Manager |
| `POST` | `/api/v1/devices/:id/reject` | Reject a device | Admin / Security Manager |

**Register Device Example (`POST /api/v1/devices`):**
```json
{
  "owner_id": "550e8400-e29b-41d4-a716-446655440000",
  "owner_type": "employee",
  "device_type": "smartphone",
  "brand": "Apple",
  "model": "iPhone 13",
  "serial_number": "SN123456789",
  "qr_token": "unique_qr_code_string"
}
```

**Reject Device Example (`POST /api/v1/devices/:id/reject`):**
```json
{
  "rejection_reason": "Invalid serial number"
}
```

---

### Visitors

| Method | Endpoint | Description | Access |
|--------|----------|-------------|--------|
| `GET` | `/api/v1/visitors` | List visitors (`?blacklisted=true`) | Any authenticated |
| `POST` | `/api/v1/visitors` | Create a visitor | Any authenticated |
| `GET` | `/api/v1/visitors/:id` | Get visitor by ID | Any authenticated |
| `PUT` | `/api/v1/visitors/:id` | Update visitor | Any authenticated |
| `POST` | `/api/v1/visitors/:id/blacklist` | Blacklist a visitor | Admin / Security Manager |

**Create Visitor Example (`POST /api/v1/visitors`):**
```json
{
  "full_name": "Jane Visitor",
  "phone_number": "+1987654321",
  "email": "jane@example.com",
  "company_name": "ACME Corp",
  "id_card_number": "ID987654"
}
```

**Blacklist Visitor Example (`POST /api/v1/visitors/:id/blacklist`):**
```json
{
  "reason": "Security incident on previous visit"
}
```

---

### Visits

| Method | Endpoint | Description | Access |
|--------|----------|-------------|--------|
| `GET` | `/api/v1/visits` | List visits (`?visitor_id=<uuid>`) | Any authenticated |
| `POST` | `/api/v1/visits` | Create a visit for a visitor | Any authenticated |
| `GET` | `/api/v1/visits/:id` | Get visit details | Any authenticated |

**Create Visit Example (`POST /api/v1/visits`):**
```json
{
  "visitor_id": "660e8400-e29b-41d4-a716-446655440001",
  "purpose": "Meeting with IT team",
  "valid_from": "2026-04-15T09:00:00Z",
  "valid_until": "2026-04-15T17:00:00Z"
}
```

---

### Scan Events

| Method | Endpoint | Description | Access |
|--------|----------|-------------|--------|
| `POST` | `/api/v1/scan` | Process a scan (guard scans QR) | Any authenticated (guard) |
| `GET` | `/api/v1/scan-events` | List recent scan events | Any authenticated |

**Process Scan Example (`POST /api/v1/scan`):**
```json
{
  "device_qr_token": "unique_qr_code_string",
  "gate_id": "770e8400-e29b-41d4-a716-446655440002"
}
```

**Response (if allowed):**
```json
{
  "allowed": true,
  "device": { ... },
  "message": "Access granted"
}
```

**Response (if denied):**
```json
{
  "allowed": false,
  "reason": "Device is not approved"
}
```

---

### Audit Logs

| Method | Endpoint | Description | Access |
|--------|----------|-------------|--------|
| `GET` | `/api/v1/audit-logs` | List audit logs with optional filters | Admin / Security Manager |

**Query Parameters:**
- `actor_id` – filter by user ID
- `target_type` & `target_id` – filter by target (e.g., `device`, `visitor`)
- Default: last 7 days

---

## 🧪 Testing Flow in Postman

1. **Register** → `POST /auth/register`
2. **Login** → `POST /auth/login` – save the returned `token`
3. **Set Authorization Header** for all `/api/v1/*` requests:
   - Header: `Authorization`
   - Value: `Bearer <token>`
4. **Create Gate** → `POST /api/v1/gates` (admin only; first user may need admin role; you can update manually in DB for testing)
5. **Register Device** → `POST /api/v1/devices`
6. **Approve Device** → `POST /api/v1/devices/:id/approve`
7. **Simulate Scan** → `POST /api/v1/scan`
8. **View Scan Events** → `GET /api/v1/scan-events`

---

## 📌 Notes

- All UUID fields in responses are strings in UUID format.
- Dates are in ISO 8601 / RFC3339 format.
- Use `http://localhost:8080` as the base URL; if running in Docker, ensure port `8080` is exposed.

Let me know if you need specific Postman collection JSON or have any questions while testing!