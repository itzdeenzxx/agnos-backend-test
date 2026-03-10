# API Specification

## 1. Base URL

| Environment         | URL                                       |
|--------------------|-------------------------------------------|
| Docker (via Nginx)  | `http://localhost`                        |
| Docker (Direct)     | `http://localhost:8090`                   |
| Local Development   | `http://localhost:8080`                   |
| Swagger UI          | `http://localhost/swagger/index.html`     |

## 2. Common Response Format

All API responses follow a standardized envelope format:

```json
// Success
{
  "success": true,
  "data": { ... }
}

// Error
{
  "success": false,
  "error": "error message description"
}
```

## 3. Authentication

Protected routes require a **Bearer Token (JWT HS256)** in the `Authorization` header:

```
Authorization: Bearer <jwt_token>
```

**JWT Payload:**

| Field     | Type   | Description                              |
|----------|--------|------------------------------------------|
| staff_id | string | UUID of the authenticated staff          |
| hospital | string | Staff's hospital — used to scope queries |
| exp      | number | Expiration time (24 hours after login)   |
| iat      | number | Issued at timestamp                      |

The `hospital` claim is extracted from the token on every protected request and used as a mandatory filter in patient queries — staff can only access patients belonging to their own hospital.

---

## 4. Endpoints

### 4.1 Health Check

**`GET /health`**

| Auth | Rate Limit |
|------|------------|
| None | 100/min    |

**Response (200):**
```json
{ "success": true, "data": { "status": "ok" } }
```

---

### 4.2 Create Staff Account

**`POST /staff/create`**

Register a new hospital staff member with login credentials.

| Auth | Content-Type     |
|------|------------------|
| None | application/json |

**Request Body:**

| Field    | Type   | Required | Constraints    | Description              |
|----------|--------|----------|----------------|--------------------------|
| username | string | Yes      | 3–100 chars    | Unique across the system |
| password | string | Yes      | 8–72 chars     | Will be hashed (BCrypt)  |
| hospital | string | Yes      | 1–100 chars    | Hospital the staff belongs to |

**Example Request:**

```bash
curl -X POST http://localhost/staff/create \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "password": "secureP@ss123",
    "hospital": "hospital-a"
  }'
```

**Response (201 Created):**

```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "username": "john_doe",
    "hospital": "hospital-a",
    "created_at": "2026-03-09T10:00:00Z"
  }
}
```

**Error Responses:**

| Status | Condition                   | Example Error                                        |
|--------|-----------------------------|------------------------------------------------------|
| 400    | Validation failed           | `"username is required; password must be at least 8 characters"` |
| 409    | Username already taken      | `"username already exists"`                          |
| 500    | Unexpected server error     | `"Internal server error"`                            |

---

### 4.3 Staff Login

**`POST /staff/login`**

Authenticate a staff member and receive a JWT token.

| Auth | Content-Type     |
|------|------------------|
| None | application/json |

**Request Body:**

| Field    | Type   | Required | Description                              |
|----------|--------|----------|------------------------------------------|
| username | string | Yes      | Staff username                           |
| password | string | Yes      | Staff password                           |
| hospital | string | Yes      | Hospital name (must match registration)  |

> **Security note:** The login endpoint verifies all three fields (username, password, hospital). If any one is incorrect, the response returns a generic "invalid credentials" message — it does not reveal which field was wrong.

**Example Request:**

```bash
curl -X POST http://localhost/staff/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "john_doe",
    "password": "secureP@ss123",
    "hospital": "hospital-a"
  }'
```

**Response (200 OK):**

```json
{
  "success": true,
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
}
```

**Error Responses:**

| Status | Condition               | Example Error                    |
|--------|-------------------------|----------------------------------|
| 400    | Invalid request body    | `"Invalid request body"`         |
| 401    | Wrong credentials       | `"Invalid username or password"` |

---

### 4.4 Search Patients

**`POST /patient/search`** 🔒 *Requires Authentication*

Search for patients belonging to the same hospital as the authenticated staff member.

| Auth         | Content-Type     | Scope                     |
|-------------|------------------|---------------------------|
| Bearer Token | application/json | Hospital-scoped (from JWT)|

**Request Body:**

All fields are **optional**. Sending an empty body `{}` returns all patients for the staff's hospital (paginated).

| Field         | Type   | Search Behavior                       | Example              |
|--------------|--------|---------------------------------------|----------------------|
| national_id  | string | Exact match                           | `"1234567890123"`    |
| passport_id  | string | Exact match                           | `"AB1234567"`        |
| first_name   | string | ILIKE partial match (Thai + English)  | `"สมชาย"` or `"Som"` |
| middle_name  | string | ILIKE partial match (Thai + English)  |                      |
| last_name    | string | ILIKE partial match (Thai + English)  | `"ใจดี"` or `"Jai"`  |
| date_of_birth| string | Exact match (YYYY-MM-DD)              | `"1990-01-15"`       |
| phone_number | string | Exact match                           | `"0812345678"`       |
| email        | string | Exact match                           | `"user@example.com"` |
| page         | int    | Page number (default: 1, min: 1)      | `1`                  |
| limit        | int    | Results per page (default: 10, max: 100)| `20`               |

**Search Logic:**

```mermaid
flowchart TD
    A["Receive search request"] --> B["Query local DB<br/>WHERE hospital = staff.hospital<br/>+ optional filters"]
    B --> C{Results found?}
    C -->|Yes| D["Return paginated results"]
    C -->|No| E{Has national_id<br/>or passport_id?}
    E -->|No| F["Return empty result"]
    E -->|Yes| G["Call External Hospital API<br/>GET /patient/search/{id}"]
    G --> H{API returned data?}
    H -->|No| F
    H -->|Yes| I["Deduplication check<br/>→ Cache to local DB<br/>→ Return result"]
```

**Example Requests:**

```bash
# Search by national ID
curl -X POST http://localhost/patient/search \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"national_id": "1234567890123"}'

# Search by name (partial match) with pagination
curl -X POST http://localhost/patient/search \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{"first_name": "สมชาย", "page": 1, "limit": 20}'

# List all patients in the hospital
curl -X POST http://localhost/patient/search \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <token>" \
  -d '{}'
```

**Response (200 OK):**

```json
{
  "success": true,
  "data": {
    "patients": [
      {
        "id": "550e8400-e29b-41d4-a716-446655440000",
        "first_name_th": "สมชาย",
        "middle_name_th": "",
        "last_name_th": "ใจดี",
        "first_name_en": "Somchai",
        "middle_name_en": "",
        "last_name_en": "Jaidee",
        "national_id": "1234567890123",
        "passport_id": "AB1234567",
        "phone_number": "0812345678",
        "email": "somchai@example.com",
        "date_of_birth": "1990-01-15",
        "gender": "M",
        "hospital": "hospital-a",
        "patient_hn": "HN0001"
      }
    ],
    "page": 1,
    "limit": 10,
    "total_count": 1
  }
}
```

**Response (200 OK — No results):**

```json
{
  "success": true,
  "data": {
    "patients": [],
    "page": 1,
    "limit": 10,
    "total_count": 0
  }
}
```

**Error Responses:**

| Status | Condition                    | Example Error                                              |
|--------|------------------------------|------------------------------------------------------------|
| 400    | Invalid request body         | `"Invalid request body"`                                   |
| 401    | Missing Authorization header | `"Authorization header is required"`                       |
| 401    | Wrong token format           | `"Authorization header must be in format: Bearer <token>"` |
| 401    | Invalid or expired token     | `"Invalid or expired token"`                               |

---

## 5. External Hospital API Integration

When a patient is not found in the local database and a `national_id` or `passport_id` is provided, the system falls back to the external Hospital A API:

| Property  | Value                                                  |
|----------|--------------------------------------------------------|
| Endpoint | `GET https://hospital-a.api.co.th/patient/search/{id}` |
| Parameter| `id` — can be either `national_id` or `passport_id`    |
| Timeout  | 10 seconds                                              |
| Behavior | Results are cached locally with `hospital` set from the searching staff's JWT |

**Response fields from external API:** `first_name_th`, `middle_name_th`, `last_name_th`, `first_name_en`, `middle_name_en`, `last_name_en`, `date_of_birth`, `patient_hn`, `national_id`, `passport_id`, `phone_number`, `email`, `gender`

Fields added during caching: `id` (auto-generated UUID), `hospital` (from JWT), `created_at`, `updated_at` (auto-generated)

---

## 6. Rate Limiting

| Property     | Value                                        |
|-------------|----------------------------------------------|
| Rate         | 100 requests per minute                      |
| Scope        | Per client IP address                        |
| Storage      | In-memory (auto-cleanup every 60s)           |
| HTTP Status  | 429 Too Many Requests                        |
| Error Message| `"Rate limit exceeded. Try again later."`    |

---

## 7. Error Code Reference

| HTTP Status | Error Type              | Description                              | Applies To           |
|------------|-------------------------|------------------------------------------|----------------------|
| 200        | —                       | Success                                  | All                  |
| 201        | —                       | Created successfully                     | /staff/create        |
| 400        | Validation error        | Missing or invalid required fields       | All POST endpoints   |
| 401        | Authentication error    | Invalid credentials or token             | /staff/login, /patient/search |
| 409        | Conflict                | Duplicate resource (username)            | /staff/create        |
| 429        | Rate limit exceeded     | Too many requests from same IP           | All                  |
| 500        | Internal server error   | Unexpected server error                  | All                  |
