# 📱 Device Entry/Exit Management System (Backend)

A centralized, automated system developed in **Go** to register, approve, verify, and track devices entering or leaving the organization. This solution replaces manual verification with a secure, **JWT-authorized** and **QR-code-driven** workflow.

## 🏗️ System Architecture

The backend follows a modular, middleware-driven architecture using the **Chi Router**:
* **Auth Module**: Multi-role registration (Employee/Guard) with domain-restricted signup.
* **JWT Service**: Dual-token system (15m Access Token / 7d Refresh Token).
* **Device Module**: CRUD for hardware registration and status tracking.
* **Admin/Manager Module**: RBAC-protected endpoints for device reviews and guard activation.
* **Scanning Module**: Gate-side verification and movement logging.

## 🚀 Tech Stack

* **Language**: [Go 1.26+](https://golang.org/)
* **Router**: [Chi v5](https://github.com/go-chi/chi) (Lightweight & Idiomatic)
* **ORM**: [GORM](https://gorm.io/)
* **Database**: [PostgreSQL 18+](https://www.postgresql.org/)
* **Security**: [JWT-Go v5](https://github.com/golang-jwt/jwt) & Bcrypt
* **Containerization**: Docker & Docker Compose

## 🛠️ Project Structure

```text
gate-entry-backend/
├── cmd/api/main.go          # Entry point, Chi Router & DB Init
├── internal/
│   ├── auth/                # JWT Generation & Refresh logic
│   ├── handlers/            # HTTP Controller logic (Login, Register, etc.)
│   ├── middleware/          # JWT Auth & Role-Based Access Control (RBAC)
│   └── models/              # GORM Schemas & Database Entities
├── .env                     # Environment Secrets (JWT_SECRET, DB_URL)
├── Dockerfile               # Multi-stage build
└── docker-compose.yaml      # Service Orchestration
```

## ⚙️ Environment Configuration

Create a `.env` file in the root directory. **Note:** The `JWT_SECRET` must be set for the server to validate tokens.

```env
# Database Configuration
DB_HOST=db
DB_PORT=5432
DB_USER=admin
DB_PASSWORD=gate_password_123
DB_NAME=gate_entry_db

# App Configuration
APP_PORT=8080

# Security
JWT_SECRET=your_super_secret_bank_key_2026
```

## 🚦 Getting Started

### 1. Execution
Initialize the database, run auto-migrations, and start the API:
```bash
docker compose up --build
```

### 2. Seeding
Initialize the system roles and gates:
* **Essential Data**: `POST /api/v1/seed/essential`
* **Test Data**: `POST /api/v1/seed/test-data`

## 🔒 Security Features

* **Domain Restriction**: Employee signup is strictly restricted to `@bankdomain.com` emails.
* **RBAC (Role-Based Access Control)**: Middleware ensures only Admins can approve devices and only Guards can log movements.
* **Token Rotation**: Implements Refresh Tokens to maintain security without forcing frequent re-logins.
* **Audit Trails**: Every administrative action and device movement is logged for compliance.

## 📡 API Endpoints (Snapshot)

| Category | Endpoint | Method | Auth |
| :--- | :--- | :--- | :--- |
| **Auth** | `/api/v1/auth/login` | `POST` | Public |
| **Auth** | `/api/v1/auth/refresh` | `POST` | Refresh Token |
| **Device** | `/api/v1/devices/register` | `POST` | Employee |
| **Admin** | `/api/v1/admin/review` | `POST` | Admin/Manager |
| **Scan** | `/api/v1/scan/verify` | `POST` | Guard |

---

### 💡 Developer Cheat Sheet
* **Follow App Logs**: `docker compose logs -f app`
* **Access Database**: `docker compose exec db psql -U admin -d gate_entry_db`
* **Reset Environment**: `docker compose down -v && docker compose up --build`

---