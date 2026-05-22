# Task Management API

Task Management API is a RESTful API built with Golang, Fiber, and PostgreSQL. It allows users to manage their own tasks and assign tasks to members of their team.

## Architecture

This project strictly follows **Clean Architecture** with **Registry Pattern** for dependency management:

```
task-management/
├── cmd/api/              # Application entry point
│   └── main.go
├── db/                   # Database migrations (embedded)
│   ├── embed.go
│   └── migrations/
│       ├── 000001_create_users_table.up.sql
│       ├── 000001_create_users_table.down.sql
│       ├── 000002_create_tasks_table.up.sql
│       ├── 000002_create_tasks_table.down.sql
│       ├── 000003_create_task_logs_table.up.sql
│       ├── 000003_create_task_logs_table.down.sql
│       ├── 000004_create_idempotency_keys_table.up.sql
│       ├── 000004_create_idempotency_keys_table.down.sql
│       ├── 000005_create_password_reset_tokens_table.up.sql
│       └── 000005_create_password_reset_tokens_table.down.sql
├── internal/
│   ├── config/           # Environment configuration
│   ├── model/            # Entities and DTOs
│   ├── repository/       # Data access layer (PostgreSQL)
│   ├── usecase/          # Business logic
│   ├── controller/       # HTTP handlers
│   ├── middleware/        # Auth, Logger, Error Handler, Idempotency
│   └── route/            # API route definitions
├── pkg/
│   ├── database/         # DB connection & migration runner
│   ├── errors/           # Structured API errors
│   ├── jwt/              # JWT token utilities
│   └── logger/           # Structured JSON logger (slog)
├── docs/                 # Swagger documentation (auto-generated)
├── Makefile              # Build, run, and swagger commands
├── .air.toml             # Hot reload configuration
└── database.sql          # Full schema reference
```

### Layer Flow
```
Request → Route → Middleware → Controller → Usecase → Repository → Database
```

## Features

- **Multi-User**: Users can register, login, and manage their own tasks.
- **JWT Authentication**: Secured endpoints using JSON Web Tokens.
- **Email Validation**: Email format is validated using RFC 5322 on register, login, and password reset.
- **Password Reset**: Users can request a reset token and reset their password without authentication.
- **Consistent Response Format**: All API responses follow `{code, message, timestamp, data}` structure.
- **Database Migrations**: Auto-run on startup using `golang-migrate` with embedded SQL files.
- **Idempotency**: `POST /api/tasks` supports the `Idempotency-Key` header to prevent duplicate creations.
- **Transactions**: Assigning a task is wrapped in a single database transaction.
- **Structured Error Handling**: All errors use consistent JSON format with `code`, `message`, `timestamp`.
- **Structured Logging**: JSON logs with unique `request_id`, method, path, status code, and latency.
- **Swagger Documentation**: Interactive API docs available at `/swagger/`.
- **Swagger Hot Reload**: Swagger docs auto-regenerate on code changes when using `make dev`.

## Requirements

- Go 1.22+
- PostgreSQL 14+

## How to Run

1. **Clone the repository**:
   ```bash
   git clone <repository-url>
   cd task-management
   ```

2. **Create the PostgreSQL database**:
   ```bash
   createdb task_db
   ```

3. **Configure environment**: Update `.env` with your database credentials:
   ```env
   PORT=3000
   DB_HOST=localhost
   DB_PORT=5432
   DB_USER=postgres
   DB_PASSWORD=secret
   DB_NAME=task_db
   DB_SSLMODE=disable
   JWT_SECRET=supersecretkey
   RESET_TOKEN_EXPIRY=1
   ```

4. **Download dependencies**:
   ```bash
   go mod tidy
   ```

5. **Run the application** (migrations run automatically on startup):
   ```bash
   go run cmd/api/main.go
   ```

6. **Access Swagger UI**: Open [http://localhost:3000/swagger/](http://localhost:3000/swagger/) in your browser.

## Swagger Hot Reload

Swagger documentation auto-regenerates when Go files change using `air`:

```bash
# Install air (automatic) and start dev server with hot reload
make dev

# Or manually regenerate swagger docs
make swagger

# Then run the server
make run
```

The `.air.toml` configuration runs `swag init` before every rebuild, ensuring Swagger docs are always in sync with your code annotations.

## Database Migrations

Migrations are managed using [`golang-migrate`](https://github.com/golang-migrate/migrate) and are **embedded** into the binary via Go's `embed.FS`. They run automatically on application startup.

| Migration | Description |
|-----------|-------------|
| `000001` | Create `users` table with indexes |
| `000002` | Create `tasks` table with indexes |
| `000003` | Create `task_logs` table with indexes |
| `000004` | Create `idempotency_keys` table with indexes |
| `000005` | Create `password_reset_tokens` table with indexes |

Migration files are located in `db/migrations/`. Each migration has an `up.sql` (apply) and `down.sql` (rollback) file.

## Running Unit Tests

All unit tests run **without** database or external service connections (using mocks):

```bash
# Run all tests
make test

# Run idempotency & race condition tests only
go test ./internal/middleware -v

# Run usecase tests (CRUD, auth, error handling)
go test ./internal/usecase -v
```

## API Endpoints

### Authentication
| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/auth/register` | Register a new user |
| `POST` | `/api/auth/login` | Login and get JWT token |
| `POST` | `/api/auth/forgot-password` | Request password reset token |
| `POST` | `/api/auth/reset-password` | Reset password using token |

### Tasks (Requires `Authorization: Bearer <token>`)
| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/tasks` | Create a new task (requires `Idempotency-Key` header) |
| `GET` | `/api/tasks` | List tasks (supports `status`, `search`, `limit`, `page` query params) |
| `GET` | `/api/tasks/:id` | Get a specific task |
| `PUT` | `/api/tasks/:id` | Update a task |
| `DELETE` | `/api/tasks/:id` | Delete a task |
| `POST` | `/api/tasks/:id/assign` | Assign task to team member (transactional) |

### Documentation
| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/swagger/*` | Interactive Swagger UI |

## Response Format

All API responses follow a consistent JSON structure:

### Success Response
```json
{
  "code": 200,
  "message": "Operation successful",
  "timestamp": "2025-01-01T00:00:00Z",
  "data": {}
}
```

### Error Response
```json
{
  "code": 400,
  "message": "Invalid email format",
  "timestamp": "2025-01-01T00:00:00Z",
  "data": null
}
```
