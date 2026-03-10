# Agnos Hospital Middleware API

A production-grade backend service that acts as middleware between hospital staff and patient data systems. Built with Go, following clean architecture principles.

## Project Overview

Hospital staff can:
- **Register** and **login** securely with JWT-based authentication
- **Search patients** across local and external hospital systems
- **View only patients** belonging to their own hospital (multi-tenant isolation)

When a patient is not found locally, the system fetches data from an external hospital API and caches it for future queries.

## Architecture

![Architecture Diagram](docs/images/architecture.jpg)


The system follows **Clean Architecture** with clear separation into layers:

| Layer        | Responsibility                                    |
|-------------|---------------------------------------------------|
| Handler     | HTTP request parsing, validation, response mapping |
| Service     | Business logic, orchestration                      |
| Repository  | Data access abstraction (GORM/PostgreSQL)          |
| Client      | External API integration                           |
| Middleware  | Auth, logging, rate limiting, recovery, tracing    |

See the [Complete Documentation (Google Docs)](https://docs.google.com/document/d/181iGegEcslZID5emt0lbaq9AkdGWz5Dp9e0Dmyw_A4Y/edit?usp=sharing) for detailed architecture documentation.

## Technology Stack

| Component        | Technology                         |
|------------------|------------------------------------|
| Language         | Go 1.26                            |
| Web Framework    | Gin                                |
| ORM              | GORM                               |
| Database         | PostgreSQL 16                      |
| Authentication   | JWT (golang-jwt/jwt)               |
| Password Hashing | bcrypt                             |
| Logging          | zap (structured)                   |
| Validation       | go-playground/validator            |
| API Docs         | Swagger / swaggo                   |
| Reverse Proxy    | Nginx                              |
| Containerization | Docker + Docker Compose            |
| Testing          | Go testing + testify + mocking     |

## Quick Start

### Prerequisites
- Docker and Docker Compose installed

### Run with Docker

```bash
docker-compose up --build
```

This starts:
- **PostgreSQL** on port 5432
- **Go API** on port 8080
- **Nginx** reverse proxy on port 80

The API is accessible at `http://localhost`.

### Verify

```bash
curl http://localhost/health
```

Expected response:
```json
{"success": true, "data": {"status": "ok"}}
```

## API Usage

### 1. Create Staff Account

```bash
curl -X POST http://localhost/staff/create \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "password": "secureP@ss123",
    "hospital": "hospital-a"
  }'
```

### 2. Login

```bash
curl -X POST http://localhost/staff/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "password": "secureP@ss123",
    "hospital": "hospital-a"
  }'
```

### 3. Search Patients (requires JWT)

```bash
curl -X POST http://localhost/patient/search \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <your-token>" \
  -d '{
    "national_id": "1234567890123",
    "page": 1,
    "limit": 10
  }'
```

## API Documentation

Interactive Swagger documentation is available at:

```
http://localhost/swagger/index.html
```

See the [Complete Documentation (Google Docs)](https://docs.google.com/document/d/181iGegEcslZID5emt0lbaq9AkdGWz5Dp9e0Dmyw_A4Y/edit?usp=sharing) for full API specification.

## Run Tests

```bash
# With Go installed locally
make test

# Or directly
go test -v -race -cover ./tests/...
```

## Project Structure

```
agnos-backend/
├── cmd/server/main.go              # Application entry point
├── internal/
│   ├── config/config.go            # Environment configuration
│   ├── database/postgres.go        # Database connection & migrations
│   ├── models/                     # GORM models (Staff, Patient)
│   ├── repository/                 # Data access layer (interfaces + implementations)
│   ├── service/                    # Business logic layer
│   ├── handler/                    # HTTP handler layer
│   ├── middleware/                 # Auth, logging, rate limiting, recovery, request ID
│   ├── client/                     # External hospital API client
│   ├── dto/                        # Request/response data transfer objects
│   ├── utils/                      # JWT, password, validation, response, pagination
│   └── router/                     # Route definitions
├── tests/                          # Unit tests with mocks
├── docs/                           # Swagger auto-generated files + images
├── nginx/nginx.conf                # Reverse proxy config
├── Dockerfile                      # Multi-stage Docker build
├── docker-compose.yml              # Full stack orchestration
├── Makefile                        # Developer commands
├── .env.example                    # Environment template
└── README.md
```

## Design Decisions

### Clean Architecture
Each layer has a single responsibility and communicates through interfaces. This makes the codebase testable, maintainable, and easy to extend.

### Dependency Injection
All dependencies are injected through constructors, enabling easy mocking in tests and flexible component swapping.

### Hospital-Level Access Control
Instead of complex RBAC, the system uses a simple but effective hospital-based tenant isolation model. The JWT token carries the staff's hospital, and every patient query is scoped to that hospital.

### Local Caching of External Data
Patient data fetched from the external hospital API is stored locally to reduce external API calls and improve response times for subsequent searches.

### Structured Logging
Using zap for high-performance structured logging, with request IDs for distributed tracing across all log entries.

### Graceful Shutdown
The server handles SIGINT/SIGTERM signals and gracefully drains in-flight requests before shutting down.

## Developer Commands

| Command            | Description                          |
|--------------------|--------------------------------------|
| `make run`         | Run the server locally               |
| `make build`       | Build the Go binary                  |
| `make test`        | Run all unit tests                   |
| `make docker-up`   | Start all services with Docker       |
| `make docker-down` | Stop and clean up Docker services    |
| `make lint`        | Run linter (requires golangci-lint)  |

## Database Schema

See the [Complete Documentation (Google Docs)](https://docs.google.com/document/d/181iGegEcslZID5emt0lbaq9AkdGWz5Dp9e0Dmyw_A4Y/edit?usp=sharing) for the full ER diagram and schema documentation.

## License

MIT
