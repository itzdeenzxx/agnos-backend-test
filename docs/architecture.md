# Project Structure

## 1. Overview

Agnos Hospital Middleware is a RESTful API that serves as middleware for searching and displaying patient information from Hospital Information Systems (HIS).

**Core functionality:**
- Staff registration & authentication (JWT)
- Patient search with hospital-scoped access control
- External Hospital API integration with local caching

## 2. Tech Stack

| Technology     | Version  | Role                                         |
|---------------|----------|----------------------------------------------|
| Go            | 1.26     | Application language                         |
| Gin           | 1.9      | HTTP framework (routing, middleware)          |
| PostgreSQL    | 16       | Primary database                             |
| GORM          | 1.31     | ORM (query builder, auto-migration)          |
| Docker        | —        | Containerization                             |
| Docker Compose| —        | Multi-service orchestration                  |
| Nginx         | Alpine   | Reverse proxy, security headers              |
| JWT (HS256)   | v5       | Stateless authentication (24hr expiry)       |
| BCrypt        | —        | Password hashing                             |
| Zap           | 1.27     | Structured logging (JSON)                    |
| testify       | 1.11     | Testing framework (assertions + mocking)     |

## 3. System Architecture

The project follows **Clean Architecture** — each layer communicates through interfaces, making every component independently testable via mocks.

```
Request → Nginx → Middleware Chain → Handler → Service → Repository → PostgreSQL
                                                       → HospitalClient → External API
```

```mermaid
graph TB
    subgraph Docker["Docker Compose Network"]
        subgraph NGINX["Nginx :80"]
            RP["Reverse Proxy<br/>Security Headers"]
        end
        subgraph API["Go API :8080"]
            MW["Middleware Chain<br/>RequestID → Recovery → Logging → RateLimit"]
            H["Handlers"]
            S["Services"]
            R["Repositories"]
            C["HospitalClient"]
        end
        subgraph DB["PostgreSQL :5432"]
            PG[("agnos_db")]
        end
    end
    EXT["Hospital A API<br/>External"]

    RP --> MW --> H --> S
    S --> R --> PG
    S --> C -.->|"fallback"| EXT

    style NGINX fill:#2d5016,stroke:#555,color:#fff
    style API fill:#1a3a5c,stroke:#555,color:#fff
    style DB fill:#5c3a1a,stroke:#555,color:#fff
```

### Layer Responsibilities

| Layer      | Responsibility                                               |
|-----------|--------------------------------------------------------------|
| Handler   | Parse HTTP request, validate input, return standardized response |
| Service   | Business logic, orchestration, external API fallback          |
| Repository| Data access abstraction (GORM queries, pagination)           |
| Client    | External Hospital API integration (HTTP client, 10s timeout) |
| Middleware| Auth, logging, rate limiting, panic recovery, request tracing |

### Middleware Pipeline

All requests pass through these middlewares in order:

1. **Request ID** — Generate/forward `X-Request-ID` for distributed tracing
2. **Recovery** — Catch panics, return structured 500 response
3. **Logging** — Log method, path, status, duration (Zap structured JSON)
4. **Rate Limit** — 100 req/min per IP, in-memory counter with auto-cleanup
5. **Auth** *(protected routes only)* — Validate JWT, extract `hospital` into context

## 4. Directory Structure

```
agnos-backend/
├── cmd/server/
│   └── main.go                      # Application entry point
│                                     # Config → DB → DI → HTTP server + graceful shutdown
│                                     # Server timeouts: Read 15s, Write 15s, Idle 60s
│
├── internal/
│   ├── client/
│   │   └── hospital_client.go        # HTTP client for Hospital A API
│   │                                  # Interface: HospitalClient
│   │                                  # 10s timeout, URL path escaping
│   │
│   ├── config/
│   │   └── config.go                 # Load from .env → env vars → defaults
│   │
│   ├── database/
│   │   └── postgres.go               # GORM PostgreSQL connection + auto-migration
│   │
│   ├── dto/                          # Data Transfer Objects
│   │   ├── patient_request.go        # SearchPatientRequest (10 optional fields)
│   │   ├── patient_response.go       # PatientResponse + PaginatedPatientResponse
│   │   ├── staff_request.go          # CreateStaffRequest + LoginRequest
│   │   └── staff_response.go         # StaffResponse + LoginResponse
│   │
│   ├── handler/                      # Presentation Layer
│   │   ├── patient_handler.go        # POST /patient/search
│   │   └── staff_handler.go          # POST /staff/create, POST /staff/login
│   │
│   ├── middleware/                    # 5 HTTP middlewares
│   │   ├── auth_middleware.go        # JWT validation → set hospital in context
│   │   ├── logging_middleware.go     # Structured request/response logging
│   │   ├── rate_limit_middleware.go  # In-memory IP-based rate limiter
│   │   ├── recovery_middleware.go    # Panic recovery → JSON 500 response
│   │   └── request_id_middleware.go  # UUID generation/forwarding
│   │
│   ├── models/                       # Domain Models (GORM)
│   │   ├── patient.go                # 16 fields + UUID PK + timestamps
│   │   └── staff.go                  # username (unique), password_hash, hospital
│   │
│   ├── repository/                   # Data Access Layer (interface-based)
│   │   ├── patient_repository.go     # CRUD + multi-field search + ILIKE + pagination
│   │   └── staff_repository.go       # Create + FindByUsername
│   │
│   ├── router/
│   │   └── router.go                 # Route registration + middleware chain
│   │
│   ├── service/                      # Business Logic Layer (interface-based)
│   │   ├── patient_service.go        # Local search → external fallback → dedup → cache
│   │   └── staff_service.go          # Register (hash password) + Login (verify + JWT)
│   │
│   └── utils/                        # Shared Utilities
│       ├── jwt.go                    # GenerateToken + ValidateToken (HS256, 24hr)
│       ├── pagination.go             # Normalize page/limit values
│       ├── password.go               # BCrypt hash + compare
│       ├── response.go               # Standardized API response {success, data, error}
│       └── validator.go              # Struct validation + error formatting
│
├── tests/                            # Unit Tests (27 test cases)
│   ├── handler_test.go               # 17 handler-level tests (HTTP integration)
│   ├── patient_test.go               # 4 patient service tests
│   ├── staff_test.go                 # 6 staff service tests
│   └── test_helpers.go               # Mock repositories, mock client, test setup
│
├── docs/                             # Documentation
│   ├── api_spec.md                   # API specification
│   ├── architecture.md               # Architecture documentation
│   ├── er_diagram.md                 # Database schema & ER diagram
│   └── docs.go                       # Swagger auto-generated
│
├── nginx/
│   └── nginx.conf                    # Reverse proxy, security headers, proxy timeouts
│
├── docker-compose.yml                # 3 services: PostgreSQL + Go API + Nginx
├── Dockerfile                        # Multi-stage build (golang:1.26 → alpine:3.19)
├── Makefile                          # build, run, test, docker-up, docker-down, lint
├── .env.example                      # Environment variable template
├── go.mod                            # Go module definition
└── README.md                         # Project overview & quick start
```

## 5. Docker Compose Services

| Service   | Image             | Port (host→container) | Description                    |
|----------|-------------------|-----------------------|--------------------------------|
| postgres | postgres:16-alpine| 5433 → 5432           | Database with healthcheck      |
| go-api   | Multi-stage build | 8090 → 8080           | Go application (depends on DB) |
| nginx    | nginx:alpine      | 80 → 80               | Reverse proxy (depends on API) |

Startup order: `postgres` (healthy) → `go-api` → `nginx`

The Go API image uses a multi-stage Docker build:
1. **Builder stage** (golang:1.26-alpine) — compile with `-ldflags="-w -s"` for smaller binary
2. **Runtime stage** (alpine:3.19) — ~15MB final image, no build tools included

## 6. Key Design Decisions

| # | Decision                          | Rationale                                                                 |
|---|----------------------------------|---------------------------------------------------------------------------|
| 1 | Clean Architecture + Interfaces  | Every layer is an interface — enables full unit test coverage via mocking |
| 2 | External API fallback with cache | Search local DB first → call external only when not found → cache result for future queries |
| 3 | Hospital scope embedded in JWT   | Stateless access control — no extra DB query per request, tamper-proof    |
| 4 | Logical relationship (no FK)     | Staff ↔ Patient linked via `hospital` field — patient data may come from external API, no direct staff reference needed |
| 5 | Deduplication on external cache  | Check `national_id + hospital` before insert to prevent duplicate records |
| 6 | ILIKE for name search            | Case-insensitive partial match for both Thai and English name fields      |
| 7 | Standardized response format     | All APIs return `{success, data, error}` — consistent client parsing      |
| 8 | Graceful shutdown                | Handle SIGINT/SIGTERM, drain in-flight requests (30s timeout)            |
