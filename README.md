# Device Entry/Exit Management System (Backend)

[cite_start]A centralized, automated system developed in **Go** to register, approve, verify, and track devices entering or leaving the organization[cite: 4, 48]. [cite_start]This solution replaces manual Excel-based verification with a secure, QR-code-driven workflow[cite: 6].

## 🏗️ System Architecture

[cite_start]The backend is built using a clean, layered architecture to support four main modules[cite: 13, 14]:
* [cite_start]**Employee Portal**: Device registration and status tracking[cite: 15, 18].
* [cite_start]**Admin Portal**: System management and audit reporting[cite: 15, 43].
* [cite_start]**Security Manager Portal**: Approval workflows and guard assignments[cite: 15, 24].
* [cite_start]**Mobile Scanner App**: Real-time QR scanning and movement logging[cite: 15, 32].

## 🚀 Tech Stack

* [cite_start]**Language**: [Go 1.26.1+](https://golang.org/) 
* **ORM**: [GORM](https://gorm.io/) (Object-Relational Mapping)
* **Database**: [PostgreSQL 18+](https://www.postgresql.org/)
* **Containerization**: Docker & Docker Compose

## 🛠️ Getting Started

### 1. Project Setup
Ensure your folder structure matches the expected Go layout:
```text
gate-entry-backend/
├── cmd/api/main.go          # Server entry point & GORM Init
├── internal/
│   └── models/models.go     # GORM Schemas (User, Device, Guard, Logs)
├── .env                     # Environment Secrets
├── Dockerfile               # Multi-stage build
└── docker-compose.yaml      # Orchestration
```

### 2. Environment Configuration
Create a `.env` file in the root directory:
```env
# Database Credentials
DB_HOST=db
DB_PORT=5432
DB_USER=admin
DB_PASSWORD=gate_password_123
DB_NAME=gate_entry_db

# App Configuration
APP_PORT=8080
```

### 3. Execution
To initialize the database, run auto-migrations, and start the API:
```bash
docker compose up --build
```

## 📊 Database Schema (Auto-Migrated)

The system automatically manages the following core entities via GORM:
* [cite_start]**Users**: Supports Roles (Employee, Security Manager, Admin)[cite: 15].
* [cite_start]**Devices**: Tracks Brand, Model, Serial Number, and Approval Status[cite: 19, 22].
* [cite_start]**Guards**: Manages IDs, gate assignments, and active status[cite: 29].
* [cite_start]**Movement Logs**: Records every IN/OUT action with timestamps[cite: 40].

## 🔒 Security Features

* [cite_start]**Domain Restriction**: Employees must register using the bank's domain email[cite: 8, 18].
* [cite_start]**QR Management**: QR codes are only generated upon Manager approval[cite: 26, 42].
* [cite_start]**Audit Trails**: Full logging of guard inspections and device movements[cite: 11, 12].

---
[cite_start]**Note**: This backend is designed to interface with a **Next.js** frontend and a **React Native** mobile application[cite: 48].
```

### Quick Commands for your Workflow:
* **Check if DB Migrated**: `docker compose exec db psql -U admin -d gate_entry_db -c "\dt"`
* **Follow App Logs**: `docker compose logs -f app`
* **Restart everything clean**: `docker compose down -v && docker compose up --build`

Since the backend is now "Operational" and the structure is documented, should we implement the **User Registration** logic to enforce that bank domain email requirement?