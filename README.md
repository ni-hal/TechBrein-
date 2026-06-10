# Project Management System

Mini project management API + dashboard built with **Go (Gin)**, **PostgreSQL**, and **Next.js**.

---

## Architecture

```
├── backend/
│   ├── cmd/
│   │   ├── main.go          # Entry point, router wiring
│   │   └── migrate/         # DB migration binary
│   ├── internal/
│   │   ├── domain/          # Models + DTOs (pure types, no deps)
│   │   ├── repository/      # DB queries (sqlx)
│   │   ├── service/         # Business logic
│   │   ├── handler/         # HTTP handlers (Gin)
│   │   └── middleware/      # JWT auth + RBAC
│   ├── migrations/          # SQL migration files
│   └── pkg/                 # Shared utilities (DB, JWT)
├── frontend/
│   └── src/app/
│       ├── login/           # Login page
│       ├── projects/        # Project list
│       └── tasks/           # Task list + create modal
├── docker-compose.yml
└── postman_collection.json
```

### Layered Architecture Flow
```
Request → Handler → Service → Repository → PostgreSQL
```
- **Handler**: parse/validate HTTP input, return HTTP responses
- **Service**: business rules, orchestration
- **Repository**: raw DB queries only

---

## ER Diagram

```
users
  id PK
  name
  email UNIQUE
  password
  role (admin | developer)
  created_at

projects
  id PK
  name
  description
  created_by FK → users.id
  created_at

tasks
  id PK
  title
  description
  status (todo | in_progress | done)
  project_id FK → projects.id
  assigned_to FK → users.id (nullable)
  due_date (nullable)
  created_at
```

---

## Setup Steps

### Option A – Docker (recommended)

```bash
# Copy env and start all services
cp backend/.env.example backend/.env
docker-compose up --build
```

Services:
- API:      http://localhost:8080
- Frontend: http://localhost:3000
- Swagger:  http://localhost:8080/swagger/index.html

### Option B – Local

**Prerequisites:** Go 1.21+, Node 20+, PostgreSQL 15+

```bash
# 1. Database
createdb projectmgmt

# 2. Backend
cd backend
cp .env.example .env        # edit DB credentials
go mod tidy
go run cmd/migrate/main.go  # run migrations
go run cmd/main.go          # start API on :8080

# 3. Frontend
cd ../frontend
npm install
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1 npm run dev
```

### Seed first admin user

```sql
INSERT INTO users (name, email, password, role)
VALUES (
  'Admin',
  'admin@example.com',
  '$2a$10$...bcrypt_hash_of_password123...',
  'admin'
);
```

Or use the Create User endpoint with an existing admin token.

---

## API Documentation

Base URL: `http://localhost:8080/api/v1`

Swagger UI: `http://localhost:8080/swagger/index.html`

### Auth

| Method | Path            | Auth | Description |
|--------|-----------------|------|-------------|
| POST   | /auth/login     | ✗    | Returns JWT token |

### Users

| Method | Path    | Auth  | Role  | Description   |
|--------|---------|-------|-------|---------------|
| POST   | /users  | ✓     | admin | Create user   |
| GET    | /users  | ✓     | any   | List users (paginated) |

### Projects

| Method | Path            | Auth | Role  | Description      |
|--------|-----------------|------|-------|------------------|
| POST   | /projects       | ✓    | any   | Create project   |
| GET    | /projects       | ✓    | any   | List projects    |
| PUT    | /projects/:id   | ✓    | any   | Update project   |
| DELETE | /projects/:id   | ✓    | admin | Delete project   |

### Tasks

| Method | Path                  | Auth | Description              |
|--------|-----------------------|------|--------------------------|
| POST   | /tasks                | ✓    | Create task              |
| GET    | /tasks                | ✓    | List tasks (filterable)  |
| PATCH  | /tasks/:id/assign     | ✓    | Assign task to user      |
| PATCH  | /tasks/:id/status     | ✓    | Update task status       |

#### Task List Query Params

| Param       | Type   | Description            |
|-------------|--------|------------------------|
| project_id  | int    | Filter by project      |
| status      | string | todo/in_progress/done  |
| assigned_to | int    | Filter by user         |
| page        | int    | Page number (default 1)|
| limit       | int    | Page size (default 10) |

---

## Environment Variables

See `backend/.env.example`:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=projectmgmt
DB_SSLMODE=disable
JWT_SECRET=your_super_secret_key_change_me
PORT=8080
```

Frontend:
```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api/v1
```

---

## Role-Based Access Control

| Action          | admin | developer |
|-----------------|-------|-----------|
| Create user     | ✓     | ✗         |
| Delete project  | ✓     | ✗         |
| All other ops   | ✓     | ✓         |

---

## Postman Collection

Import `postman_collection.json`. The Login request auto-saves the token as `{{token}}` for all subsequent requests.
