# Payrool

A Go-based RESTful student allowance and payroll management API built with Go's standard `net/http` package and an embedded SQLite database.

## Overview

Managing student stipends manually across attendance sheets and spreadsheets is error-prone and lacks clear approval controls. Payrool automates student registration, daily attendance tracking, attendance-threshold eligibility evaluation, and multi-stage payroll approval and disbursement behind an authenticated REST API.

It is designed for administrators, program managers, attendance officers, and staff who need an auditable, role-governed backend for calculating and approving student allowances.

## Features

- **JWT Authentication & Bcrypt Security:** Implements user registration and login (`/api/auth/register`, `/api/auth/login`) with bcrypt password hashing and custom HMAC-SHA256 JWT token verification (`internal/user/auth.go`).
- **Role-Based Access Control (RBAC):** Enforces distinct permissions for `admin`, `manager`, `attendance_officer`, and `staff` across routes using `user.RequireRole(...)`.
- **Student Management:** Supports creating, listing, viewing, and updating student profiles along with configurable daily stipend rates (`/api/students`).
- **Attendance Tracking:** Records and manages daily attendance statuses (`present`, `absent`, `late`, `excused`) with per-student history lookups (`/api/attendance`).
- **Eligibility & Payroll Calculation:** Evaluates whether a student meets the 70% attendance threshold (`internal/eligibility/service.go`) and computes gross payable stipends over a date range (`/api/payroll/calculate`).
- **Approval & Disbursement Lifecycle:** Transitions payroll records through `pending` → `approved` → `paid` via dedicated `/api/payroll/{id}/approve` and `/api/payroll/{id}/pay` endpoints.
- **Embedded SQLite Persistence & Health Probes:** Uses pure-Go SQLite (`modernc.org/sqlite`) with automatic table initialization (`internal/database/database.go`) plus `/health` and `/ready` endpoints.

## Technology Stack

- Language: Go
- Framework: Go standard library (`net/http`), `golang.org/x/crypto`
- Database: SQLite (`modernc.org/sqlite`)
- Testing tools: Go `testing` package (`net/http/httptest` for handler tests)

## Project Structure

```text
pay-roll/
├── cmd/
│   └── server/
│       └── main.go                   # HTTP server, routing & dependency wiring
├── internal/
│   ├── database/
│   │   └── database.go               # SQLite connection & table schema setup
│   ├── user/                         # Auth, JWT handling, RBAC middleware & user service
│   ├── student/                      # Student CRUD handlers, service, repository & tests
│   ├── attendance/                   # Attendance logging, service, repository & tests
│   ├── eligibility/                  # 70% attendance eligibility evaluation logic
│   └── payroll/                      # Payroll calculation, approval, payout & tests
├── go.mod                            # Go module definition & dependencies
├── go.sum                            # Dependency checksums
└── payrool.db                        # Embedded SQLite database file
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
3. Optionally configure the JWT signing secret for non-development use:
   ```bash
   export PAYROOL_JWT_SECRET="your-secret-key"
   ```

## Running the Application

Start the HTTP API server (listens on port `8080` and initializes SQLite tables automatically):

```bash
go run ./cmd/server
```

Verify the server is running:

```bash
curl http://localhost:8080/health
curl http://localhost:8080/ready
```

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

Unit and handler tests are organized across `internal/student/`, `internal/attendance/`, and `internal/payroll/`.

Run the test suite with Go:

```bash
go test ./...
```

For verbose output or individual packages:

```bash
go test ./... -v
go test ./internal/student/... -v
go test ./internal/attendance/... -v
go test ./internal/payroll/... -v
```

## Project Status

Completed backend API project.

## What I Learned

- Structuring a Go backend using a clean `handler` → `service` → `repository` layered architecture with explicit dependency injection in `cmd/server/main.go`.
- Implementing JWT signing/verification and role-based middleware in Go without heavy web frameworks.
- Persisting relational records in embedded SQLite (`modernc.org/sqlite`) and testing handlers, services, and repositories with Go's `testing` and `httptest` packages.

## Author

Adanu Oche Gabriel

GitHub: https://github.com/Aocheg
