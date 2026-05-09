# MaiMelali — Backend Documentation

> Go microservices untuk platform loyalty point MaiMelali

**Status: Phase 2 — Development starts after Web MVP launch**

---

## Tech Stack

| Technology | Purpose |
|-----------|---------|
| **Go (Golang)** | Primary backend language |
| **Gin / Fiber** | HTTP framework (TBD based on performance benchmarks) |
| **PostgreSQL** | Primary database (local development) |
| **Azure SQL** | Production database |
| **JWT** | Stateless authentication tokens |
| **Azure AD SSO** | Enterprise / admin single sign-on |
| **Redis** | Session cache, rate limiting, job queue |
| **Azure Container Apps** | Production deployment |
| **Docker** | Containerization |

---

## Architecture Overview

MaiMelali uses a **microservices architecture** where each domain is an independent Go service with its own database schema, communicating via internal HTTP or message queue.

```
                    ┌─────────────────────┐
                    │   API Gateway        │
                    │  (Nginx / AGIC)      │
                    └────────┬────────────┘
                             │
          ┌──────────────────┼──────────────────┐
          │                  │                  │
    ┌─────▼─────┐     ┌──────▼──────┐    ┌──────▼──────┐
    │  Auth      │     │   Point     │    │  Business   │
    │  Service  │     │   Service   │    │  Service    │
    └─────┬─────┘     └──────┬──────┘    └──────┬──────┘
          │                  │                  │
          └──────────┬───────┴──────────────────┘
                     │
          ┌──────────┴──────────┐
          │                     │
    ┌─────▼─────┐        ┌──────▼──────┐
    │   Visit   │        │ Notification│
    │  Service  │        │   Service   │
    └───────────┘        └─────────────┘
```

---

## Microservices

### 1. Auth Service (`/backend/auth/`)

Handles all authentication and identity management.

**Responsibilities:**
- Guide registration & login (email/phone + password)
- Business owner registration & login
- JWT token generation, refresh, and revocation
- Azure AD SSO for admin access
- Identity verification (KTP/NIB upload + manual review)
- Role-based access control (RBAC): Guide, BusinessOwner, Admin

**Key Endpoints:**
```
POST /auth/register/guide
POST /auth/register/business
POST /auth/login
POST /auth/refresh
POST /auth/logout
GET  /auth/me
```

---

### 2. Point Service (`/backend/point/`)

Core business logic for the loyalty point system.

**Responsibilities:**
- Calculate points earned per visit based on business rules
- Accumulate and track guide point balances
- Process reward redemption requests
- Anti-fraud validation (minimum interval between scans, geolocation check)
- Point transaction history

**Key Endpoints:**
```
GET  /points/balance/:guideId
GET  /points/history/:guideId
POST /points/earn           ← triggered by Visit Service
POST /points/redeem
GET  /points/redemptions/:businessId
PUT  /points/redemptions/:id/approve
PUT  /points/redemptions/:id/reject
```

---

### 3. Business Service (`/backend/business/`)

Manages business profiles, QR codes, and reward catalogs.

**Responsibilities:**
- Business profile CRUD
- Generate unique QR codes per venue/event
- Define point reward rules per business
- Manage reward catalog (name, description, point cost, quantity)
- Business subscription management

**Key Endpoints:**
```
GET  /businesses
POST /businesses
GET  /businesses/:id
PUT  /businesses/:id
POST /businesses/:id/qr-codes
GET  /businesses/:id/qr-codes
POST /businesses/:id/rewards
GET  /businesses/:id/rewards
PUT  /businesses/:id/rewards/:rewardId
```

---

### 4. Visit Service (`/backend/visit/`)

Handles QR code scanning and visit event recording.

**Responsibilities:**
- Validate QR code authenticity and expiry
- Record visit events (guide ID, business ID, timestamp, location hash)
- Trigger Point Service to award points after validation
- Prevent duplicate scans (cooldown enforcement)
- Visit history for guide and business

**Key Endpoints:**
```
POST /visits/scan             ← guide scans QR code
GET  /visits/guide/:guideId
GET  /visits/business/:businessId
GET  /visits/:id
```

---

### 5. Notification Service (`/backend/notification/`)

Event-driven service for all platform notifications.

**Responsibilities:**
- Send email notifications (via Azure Communication Services / SendGrid)
- Send web push notifications
- (Phase 2) Send mobile push notifications (FCM)
- Event types: point earned, redemption requested/approved/rejected, new reward available

**Key Endpoints:**
```
POST /notifications/send      ← internal, triggered by other services
GET  /notifications/:userId
PUT  /notifications/:id/read
```

---

## Folder Structure Plan

```
backend/
├── auth/
│   ├── cmd/main.go
│   ├── internal/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── model/
│   ├── Dockerfile
│   └── go.mod
├── point/
│   ├── cmd/main.go
│   ├── internal/
│   │   ├── handler/
│   │   ├── service/
│   │   ├── repository/
│   │   └── model/
│   ├── Dockerfile
│   └── go.mod
├── business/
│   └── (same structure)
├── visit/
│   └── (same structure)
├── notification/
│   └── (same structure)
├── shared/               ← shared Go modules (middleware, errors, JWT utils)
│   ├── middleware/
│   ├── jwt/
│   └── errors/
├── docker-compose.yml    ← local dev: all services + postgres + redis
└── .gitkeep
```

---

## Database

### Local Development

- **Engine:** PostgreSQL 15
- **Tool:** Docker Compose
- **Connection:** `postgres://maimelali:password@localhost:5432/maimelali_dev`

### Production

- **Engine:** Azure SQL (PostgreSQL-compatible via Azure Database for PostgreSQL Flexible Server)
- **Connection:** via Azure Key Vault secrets
- **Backups:** Automated daily backups, 7-day retention

### Schema Design Principles

- Each microservice owns its own schema/tables (database-per-service or schema-per-service)
- UUID primary keys for all entities
- Soft deletes (`deleted_at` timestamp) for critical records
- `created_at` / `updated_at` on all tables
- No cross-service foreign keys — reference by UUID only

---

## Authentication Design

### JWT Tokens

```
Access Token:   15 minutes TTL, stored in memory (not localStorage)
Refresh Token:  30 days TTL, stored in httpOnly cookie
```

**JWT Payload:**
```json
{
  "sub": "user-uuid",
  "role": "guide | business_owner | admin",
  "iat": 1234567890,
  "exp": 1234568790
}
```

### Azure AD SSO (Admin Only)

Admin users authenticate via Azure Active Directory using OAuth 2.0 / OIDC. Managed via `auth-service`.

---

## API Design Principles

1. **RESTful** — resources are nouns, HTTP verbs describe actions
2. **JSON everywhere** — `Content-Type: application/json`
3. **Consistent error format:**
   ```json
   {
     "error": {
       "code": "POINT_INSUFFICIENT",
       "message": "Saldo poin tidak cukup untuk redeem reward ini.",
       "details": {}
     }
   }
   ```
4. **Pagination** via `?page=1&limit=20` query params
5. **Versioning** via URL prefix: `/api/v1/`
6. **Rate limiting** via Redis: 100 req/min per IP, 1000 req/min per authenticated user

---

## How to Run Locally (Phase 2)

*Placeholder — implementation starts in Phase 2*

```bash
# Start all services + dependencies with Docker Compose
cd web/backend
docker-compose up -d

# Run a specific service in development mode
cd auth
go run cmd/main.go

# Run tests
go test ./...

# Build all services
docker-compose build
```

**Ports (local):**
| Service | Port |
|---------|------|
| Auth | 8081 |
| Point | 8082 |
| Business | 8083 |
| Visit | 8084 |
| Notification | 8085 |
| PostgreSQL | 5432 |
| Redis | 6379 |

---

## Deployment — Azure Container Apps

Each microservice is containerized (Docker) and deployed as an independent Container App on Azure Container Apps.

```
Azure Container Apps Environment: maimelali-prod
├── auth-service       (container app)
├── point-service      (container app)
├── business-service   (container app)
├── visit-service      (container app)
└── notification-service (container app)
```

**CI/CD:** GitHub Actions → Build Docker image → Push to Azure Container Registry → Deploy to Azure Container Apps.

---

## Security Checklist (Phase 2)

- [ ] All endpoints require valid JWT (except public auth endpoints)
- [ ] Input validation on all request bodies (binding tags in Go)
- [ ] SQL injection prevention via parameterized queries (pgx/sqlx)
- [ ] Rate limiting on auth endpoints (prevent brute force)
- [ ] QR code anti-replay protection (nonce + expiry)
- [ ] CORS configured for frontend domain only
- [ ] Secrets managed via Azure Key Vault
- [ ] HTTPS enforced in production
- [ ] Audit log for all point transactions
