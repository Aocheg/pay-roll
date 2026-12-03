# Payrool

[![CI](https://github.com/Aocheg/pay-roll/actions/workflows/ci.yml/badge.svg)](https://github.com/Aocheg/pay-roll/actions/workflows/ci.yml)

A Go-based RESTful student allowance and payroll management API built with Go's standard `net/http` package, embedded SQLite persistence, interactive Swagger UI (`/docs`), Docker support, and GitHub Actions CI.

## Overview

Managing student stipends manually across attendance sheets and spreadsheets is error-prone and lacks clear approval controls. Payrool automates student registration, daily attendance tracking, attendance-threshold eligibility evaluation, and multi-stage payroll approval and disbursement behind an authenticated REST API.

It is designed for administrators, program managers, attendance officers, and staff who need an auditable, role-governed backend for calculating and approving student allowances.

## Features

- **JWT Authentication & Bcrypt Security:** Implements user registration and login (`/api/auth/register`, `/api/auth/login`) with bcrypt password hashing and custom HMAC-SHA256 JWT token verification (`internal/user/auth.go`).
- **Role-Based Access Control (RBAC):** Enforces distinct permissions for `admin`, `manager`, `attendance_officer`, and `staff` across routes using `user.RequireRole(...)`.
- **Student Management:** Supports creating, listing, viewing, and updating student profiles along with configurable daily stipend rates (`/api/students`).
- **Attendance Tracking:** Records and manages daily attendance statuses (`present`, `absent`, `late`, `excused`) with per-student history lookups (`/api/attendance`).
- **Eligibility & Payroll Calculation / Recalculation:** Evaluates whether a student meets the 70% attendance threshold (`internal/eligibility/service.go`), computes gross payable stipends (`/api/payroll/calculate`), and supports recalculating `pending` payrolls after attendance updates (`/api/payroll/recalculate`).
- **Validated Approval & Disbursement Lifecycle:** Enforces state transitions through `pending` → `approved` → `paid` (preventing unapproved payouts or invalid state regressions) via `/api/payroll/{id}/approve` and `/api/payroll/{id}/pay`.
- **Interactive OpenAPI / Swagger UI & Probes:** Serves `/openapi.json`, `/docs`, `/health`, and `/ready`.
- **Containerized & Cloud Deployment Ready:** Includes a multi-stage `Dockerfile`, `docker-compose.yml` with persistent volume storage, and a `render.yaml` deployment blueprint.

## Technology Stack

- Language: Go
- Framework: Go standard library (`net/http`, `embed`), `golang.org/x/crypto`
- Database: SQLite (`modernc.org/sqlite`)
- Testing tools: Go `testing` package (`net/http/httptest` for HTTP handler tests)
- DevOps & Docs: Docker, Docker Compose, Render (`render.yaml`), GitHub Actions CI, OpenAPI 3.0 / Swagger UI

## Project Structure

```text
pay-roll/
├── .github/workflows/ci.yml          # GitHub Actions CI (go vet, go test, binary build)
├── Dockerfile                        # Multi-stage container image
├── docker-compose.yml                # Container runtime with persistent SQLite volume
├── render.yaml                       # Render cloud deployment blueprint
├── cmd/
│   └── server/
│       ├── main.go                   # HTTP server, routing, Swagger UI & dependency wiring
│       └── openapi.json              # Embedded OpenAPI 3.0 specification
├── internal/
│   ├── database/
│   │   └── database.go               # SQLite connection & table schema setup
│   ├── user/                         # Auth, JWT handling, RBAC middleware & user service
│   ├── student/                      # Student CRUD handlers, service, repository & tests
│   ├── attendance/                   # Attendance logging, service, repository & tests
│   ├── eligibility/                  # 70% attendance eligibility evaluation logic
│   └── payroll/                      # Payroll calculation, recalculation, approval & tests
├── go.mod                            # Go module definition & dependencies
├── go.sum                            # Dependency checksums
└── payrool.db                        # Default local SQLite database file
```

## Getting Started

1. Clone the repository:
   ```bash
   git clone https://github.com/Aocheg/pay-roll.git
   cd pay-roll
   ```
2. Download Go module dependencies:
   ```bash
   go mod download
   ```
3. Configure optional environment variables:
   ```bash
   export PAYROOL_JWT_SECRET="your-secret-key"
   export PAYROOL_DB_PATH="payrool.db"
   export PORT="8080"
   ```

## Running the Application

### Option 1: Local Go Runtime

```bash
go run ./cmd/server
```

### Option 2: Docker Compose

```bash
docker compose up --build
```

Once running, access:
- Interactive Swagger UI: `http://localhost:8080/docs`
- OpenAPI Spec: `http://localhost:8080/openapi.json`
- Health & Readiness Probes: `http://localhost:8080/health`, `http://localhost:8080/ready`

## Usage

Example workflow for registering an admin user, logging in, creating a student, recording attendance, and calculating payroll:

```bash
# 1. Register an admin user
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123","full_name":"System Admin","email":"admin@example.com","role":"admin"}'

# 2. Login to receive a JWT token
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"admin123"}'

# 3. Create a student (pass Bearer token from login)
curl -X POST http://localhost:8080/api/students \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"student_no":"STU001","full_name":"Ada Lovelace","email":"ada@example.com","phone":"08012345678","program":"Software Engineering","daily_rate":7500}'

# 4. Record attendance and calculate payroll
curl -X POST http://localhost:8080/api/attendance \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"student_id":1,"attendance_date":"2026-10-01","status":"present"}'

curl -X POST http://localhost:8080/api/payroll/calculate \
  -H "Authorization: Bearer <TOKEN>" \
  -H "Content-Type: application/json" \
  -d '{"student_id":1,"period_start":"2026-10-01","period_end":"2026-10-31"}'
```

## Testing

Unit and integration tests cover `internal/student/` (service, repository, handler), `internal/attendance/`, and `internal/payroll/` (including 70% boundary eligibility, attendance-update recalculation, and `pending → approved → paid` state transition enforcement).

Run the full test suite and static analysis:

```bash
go vet ./...
go test ./... -v
```

Run tests per domain package:

```bash
go test ./internal/student/... -v
go test ./internal/attendance/... -v
go test ./internal/payroll/... -v
```

Verified in GitHub Actions CI (`.github/workflows/ci.yml`):
- `go vet ./...` passed
- **29 Go unit and HTTP integration tests passed** across `internal/attendance` (2), `internal/payroll` (6), and `internal/student` (21)
- Binary build (`go build ./cmd/server`) passed

## Project Status

Completed backend API project with CI automation and container/cloud deployment configuration.

## What I Learned

- Structuring a Go backend using a clean `handler` → `service` → `repository` layered architecture with explicit dependency injection in `cmd/server/main.go`.
- Enforcing business state transitions and attendance recalculation rules with unit and `httptest` integration tests.
- Embedding OpenAPI 3.0 documentation, packaging multi-stage Docker builds, and automating test execution with GitHub Actions CI.

## Author

Adanu Oche Gabriel

GitHub: https://github.com/Aocheg
