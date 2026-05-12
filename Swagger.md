Got it — since the frontend team will primarily use **Swagger UI**, here’s a section you can add to the README that walks through **all the new features** using Swagger, step by step. No curl required – just point, click, and fill in the JSON.

---

## 🧪 Swagger UI Demonstration Guide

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