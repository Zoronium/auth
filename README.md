# Auth Service

Production-grade authentication service built with Go and Fiber, following microservice best practices.

## Features

### Core Capabilities
- ✅ User registration and authentication
- ✅ JWT-based access tokens (RS256)
- ✅ Opaque refresh tokens with rotation
- ✅ Token introspection
- ✅ Role-based access control (RBAC)
- ✅ Argon2id password hashing
- ✅ Rate limiting (login, refresh, introspect)

### Security
- ✅ Stateless JWT authentication
- ✅ Refresh token rotation
- ✅ Token revocation
- ✅ Account locking
- ✅ Secure password hashing (Argon2id)
- ✅ JWKS endpoint for public key distribution

### Observability
- ✅ Structured logging (zerolog)
- ✅ Prometheus metrics
- ✅ Request tracing
- ✅ Health checks

## Tech Stack

- **Language:** Go 1.25+
- **Framework:** Fiber v2
- **Database:** PostgreSQL
- **Crypto:** Argon2id, RS256 JWT
- **Logging:** zerolog
- **Metrics:** Prometheus

## Architecture

```
auth-service/
├── cmd/                    # Application entrypoint (not used currently)
├── pkg/                    # Public packages
│   └── crypto/            # Password hashing, JWT generation
├── src/
│   ├── config/            # Configuration management
│   ├── controllers/       # HTTP handlers
│   ├── middleware/        # JWT validation, rate limiting
│   ├── metrics/           # Prometheus metrics
│   ├── model/             # Data models
│   ├── repository/        # Database operations
│   ├── router/            # Route definitions
│   └── services/          # Business logic
├── migrations/            # SQL migrations
├── main.go               # Application bootstrap
└── go.mod
```

## API Endpoints

### Public API (v1)

#### Register
```
POST /v1/auth/register
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword123"
}
```

#### Login
```
POST /v1/auth/login
Content-Type: application/json

{
  "email": "user@example.com",
  "password": "securepassword123"
}

Response:
{
  "access_token": "eyJhbGc...",
  "refresh_token": "random-secure-token",
  "expires_in": 900,
  "token_type": "Bearer",
  "issued_at": "2026-01-11T..."
}
```

#### Refresh Token
```
POST /v1/auth/refresh
Content-Type: application/json

{
  "refresh_token": "previous-refresh-token"
}
```

#### Logout
```
POST /v1/auth/logout
Content-Type: application/json

{
  "refresh_token": "current-refresh-token"
}
```

#### Introspect
```
GET /v1/auth/introspect
Authorization: Bearer <access_token>

Response:
{
  "active": true,
  "user_id": "uuid",
  "email": "user@example.com",
  "exp": 1234567890,
  "iat": 1234567890
}
```

#### Me (Protected)
```
GET /v1/auth/me
Authorization: Bearer <access_token>
```

### Internal API

#### Get User by ID
```
GET /internal/users/:id
```

### Infrastructure Endpoints

#### Health Check
```
GET /health
```

#### Prometheus Metrics
```
GET /metrics
```

#### JWKS (Public Key)
```
GET /jwks.json
```

## Database Schema

### Users
- `id` (UUID, PK)
- `email` (unique, indexed)
- `password_hash`
- `status` (active/locked)
- `created_at`, `updated_at`, `deleted_at`

### Refresh Tokens
- `id` (UUID, PK)
- `user_id` (FK → users)
- `hash` (indexed, unique)
- `expires_at` (indexed)
- `revoked` (indexed)
- `created_at`, `updated_at`

### Roles
- `id` (UUID, PK)
- `name` (unique)
- `created_at`, `updated_at`, `deleted_at`

### User Roles (Junction Table)
- `id` (UUID, PK)
- `user_id` (FK → users)
- `role_id` (FK → roles)
- `created_at`

## Setup & Installation

### Prerequisites
- Go 1.25+
- PostgreSQL 14+
- Docker (optional)

### Local Development

1. **Clone and setup**
```bash
cd auth
cp .env.example .env
# Edit .env with your configuration
```

2. **Install dependencies**
```bash
go mod tidy
```

3. **Setup database**
```bash
# Create database
createdb auth_db

# Run migrations (auto-migrate runs on startup)
# Or manually apply from migrations/ folder
```

4. **Run the service**
```bash
go run main.go
# or with air for hot reload
air
```

### Docker Deployment

```bash
# Build image
docker build -t auth-service:latest .

# Run container
docker run -p 3000:3000 \
  -e DB_HOST=postgres \
  -e DB_PASSWORD=secret \
  auth-service:latest
```

### Kubernetes (with Tilt)

```bash
tilt up
```

## Configuration

All configuration via environment variables (see `.env.example`):

- **Server:** Port, timeouts
- **Database:** Connection details
- **JWT:** Token durations, issuer, audience
- **Security:** Rate limits

## Security Best Practices

1. **Password Storage**
   - Argon2id with cost factor 3, 64MB memory
   - Per-user salts
   - Never log or expose passwords

2. **Token Management**
   - Short-lived access tokens (15 min)
   - Long-lived refresh tokens (7 days)
   - Token rotation on refresh
   - Hash refresh tokens before storage

3. **Rate Limiting**
   - Login: 5 attempts/minute
   - Refresh: 10 attempts/minute
   - Introspect: 20 attempts/minute

4. **JWT Validation**
   - RS256 algorithm only
   - Verify aud, iss, exp claims
   - Public key exposed via /jwks.json

## Monitoring

### Metrics (Prometheus)
- `auth_http_requests_total` - HTTP request count
- `auth_http_request_duration_seconds` - Request latency
- `auth_login_attempts_total` - Login attempts by status
- `auth_token_refresh_total` - Token refresh count
- `auth_token_revocations_total` - Token revocations
- `auth_active_users` - Active user count

### Logs (Structured)
- Zerolog JSON format
- Request IDs for tracing
- Error tracking

## Testing

```bash
# Run tests
go test ./...

# With coverage
go test -cover ./...

# Integration tests
go test -tags=integration ./...
```

## Production Checklist

- [ ] Use strong DB passwords
- [ ] Enable SSL/TLS for database
- [ ] Configure CORS properly
- [ ] Set up proper log aggregation
- [ ] Enable Prometheus scraping
- [ ] Implement key rotation
- [ ] Set up alerting
- [ ] Configure backups
- [ ] Use secrets management (Vault, K8s secrets)
- [ ] Enable audit logging

## License

MIT
