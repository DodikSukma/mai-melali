# MaiMelali Auth Service — API Documentation

Base URL: `http://localhost:8001`  
API Version: `v1`  
Content-Type: `application/json`

---

## Standard Response Envelope

Every response — success or error — is wrapped in this envelope.

### Success
```json
{
  "success": true,
  "message": "Login berhasil.",
  "data": { ... },
  "meta": {
    "timestamp": "2026-05-10T10:00:00Z",
    "version": "v1"
  }
}
```

### Error
```json
{
  "success": false,
  "message": "Email atau password salah.",
  "error": {
    "code": "INVALID_CREDENTIALS",
    "details": []
  },
  "meta": {
    "timestamp": "2026-05-10T10:00:00Z",
    "version": "v1"
  }
}
```

### Error Codes Reference

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `INVALID_CREDENTIALS` | 401 | Email or password is wrong |
| `USER_NOT_FOUND` | 404 | User does not exist |
| `EMAIL_ALREADY_EXISTS` | 422 | Email is already registered |
| `PHONE_ALREADY_EXISTS` | 422 | Phone number already registered |
| `TOKEN_EXPIRED` | 401 | JWT access token has expired |
| `TOKEN_INVALID` | 401 | Token is malformed or signature is wrong |
| `TOKEN_REVOKED` | 401 | Refresh token has been revoked |
| `UNAUTHORISED` | 401 | No auth header provided |
| `FORBIDDEN` | 403 | Authenticated but lacks permission |
| `VALIDATION_ERROR` | 422 | Request body failed validation |
| `RATE_LIMIT_EXCEEDED` | 429 | Too many requests from this IP |
| `ACCOUNT_INACTIVE` | 403 | Account has been suspended |
| `PASSWORD_TOO_WEAK` | 422 | Password does not meet policy |
| `INTERNAL_SERVER_ERROR` | 500 | Unexpected server error |

---

## Endpoints

### 1. Health Check

**`GET /api/v1/health`**

Returns the service status. No authentication required. Use this for load balancer health checks.

#### Response `200 OK`
```json
{
  "success": true,
  "message": "Auth service berjalan normal.",
  "data": {
    "service": "maimelali-auth",
    "status": "ok"
  },
  "meta": { "timestamp": "2026-05-10T10:00:00Z", "version": "v1" }
}
```

#### cURL
```bash
curl http://localhost:8001/api/v1/health
```

---

### 2. Register

**`POST /api/v1/auth/register`**

Creates a new user account. Returns access and refresh tokens immediately — the user is logged in after registration.

**Rate limited:** 5 requests/minute per IP.

#### Request Headers
| Header | Value |
|--------|-------|
| `Content-Type` | `application/json` |

#### Request Body

| Field | Type | Required | Validation |
|-------|------|----------|-----------|
| `full_name` | string | ✓ | min 2, max 255 chars |
| `email` | string | ✓ | valid email format, must be unique |
| `password` | string | ✓ | min 8 chars, ≥1 uppercase, ≥1 digit, ≥1 special char |
| `phone` | string | ✓ | Indonesian format: `+62xxxxxxxxxx` |
| `role` | string | ✓ | `"guide"` or `"business_owner"` |

```json
{
  "full_name": "Wayan Surya",
  "email": "wayan@gmail.com",
  "password": "MySecure1!",
  "phone": "+6281234567890",
  "role": "guide"
}
```

#### Response `201 Created`
```json
{
  "success": true,
  "message": "Registrasi berhasil! Selamat datang di MaiMelali.",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
    "token_type": "Bearer",
    "expires_in": 900,
    "user": {
      "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "email": "wayan@gmail.com",
      "full_name": "Wayan Surya",
      "phone": "+6281234567890",
      "is_verified": false,
      "is_active": true,
      "roles": ["guide"],
      "created_at": "2026-05-10T10:00:00Z"
    }
  },
  "meta": { "timestamp": "2026-05-10T10:00:00Z", "version": "v1" }
}
```

#### Error Responses

| Scenario | Code | HTTP |
|----------|------|------|
| Email already registered | `EMAIL_ALREADY_EXISTS` | 422 |
| Invalid phone format | `VALIDATION_ERROR` | 422 |
| Weak password | `PASSWORD_TOO_WEAK` | 422 |
| Missing required fields | `VALIDATION_ERROR` | 422 |
| Rate limit exceeded | `RATE_LIMIT_EXCEEDED` | 429 |

#### cURL
```bash
curl -X POST http://localhost:8001/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "full_name": "Wayan Surya",
    "email": "wayan@gmail.com",
    "password": "MySecure1!",
    "phone": "+6281234567890",
    "role": "guide"
  }'
```

---

### 3. Login

**`POST /api/v1/auth/login`**

Authenticates a user with email and password. Returns JWT access token (15 min) and refresh token (7 days).

**Rate limited:** 5 requests/minute per IP.

#### Request Body

| Field | Type | Required |
|-------|------|----------|
| `email` | string | ✓ |
| `password` | string | ✓ |

```json
{
  "email": "wayan@gmail.com",
  "password": "MySecure1!"
}
```

#### Response `200 OK`
```json
{
  "success": true,
  "message": "Login berhasil.",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "550e8400-e29b-41d4-a716-446655440000",
    "token_type": "Bearer",
    "expires_in": 900,
    "user": {
      "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
      "email": "wayan@gmail.com",
      "full_name": "Wayan Surya",
      "phone": "+6281234567890",
      "is_verified": false,
      "is_active": true,
      "roles": ["guide"],
      "last_login_at": "2026-05-10T10:00:00Z",
      "created_at": "2026-05-01T08:00:00Z"
    }
  },
  "meta": { "timestamp": "2026-05-10T10:00:00Z", "version": "v1" }
}
```

#### Error Responses

| Scenario | Code | HTTP |
|----------|------|------|
| Wrong email or password | `INVALID_CREDENTIALS` | 401 |
| Account suspended | `ACCOUNT_INACTIVE` | 403 |
| Rate limit exceeded | `RATE_LIMIT_EXCEEDED` | 429 |

#### cURL
```bash
curl -X POST http://localhost:8001/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "wayan@gmail.com", "password": "MySecure1!"}'
```

---

### 4. Refresh Token

**`POST /api/v1/auth/refresh`**

Issues a new access token + refresh token pair. The old refresh token is immediately revoked (one-time use / token rotation). Store the new refresh token for the next refresh call.

#### Request Body

| Field | Type | Required |
|-------|------|----------|
| `refresh_token` | string | ✓ |

```json
{
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
}
```

#### Response `200 OK`
```json
{
  "success": true,
  "message": "Token berhasil diperbarui.",
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "661f9511-f30c-52e5-b827-557766551111",
    "token_type": "Bearer",
    "expires_in": 900,
    "user": { ... }
  }
}
```

#### Error Responses

| Scenario | Code | HTTP |
|----------|------|------|
| Token expired or not found | `TOKEN_INVALID` | 401 |
| Token already revoked | `TOKEN_INVALID` | 401 |

#### cURL
```bash
curl -X POST http://localhost:8001/api/v1/auth/refresh \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "550e8400-e29b-41d4-a716-446655440000"}'
```

---

### 5. Logout

**`POST /api/v1/auth/logout`**

Revokes the provided refresh token, ending that session. The access token will expire naturally (within 15 minutes). For immediate invalidation on all devices, use Change Password.

#### Request Body

| Field | Type | Required |
|-------|------|----------|
| `refresh_token` | string | ✓ |

```json
{
  "refresh_token": "550e8400-e29b-41d4-a716-446655440000"
}
```

#### Response `200 OK`
```json
{
  "success": true,
  "message": "Logout berhasil.",
  "data": null,
  "meta": { "timestamp": "2026-05-10T10:00:00Z", "version": "v1" }
}
```

#### cURL
```bash
curl -X POST http://localhost:8001/api/v1/auth/logout \
  -H "Content-Type: application/json" \
  -d '{"refresh_token": "550e8400-e29b-41d4-a716-446655440000"}'
```

---

### 6. Get My Profile *(Protected)*

**`GET /api/v1/auth/me`**

Returns the authenticated user's full profile including their roles.

**Authentication required:** `Authorization: Bearer <access_token>`

#### Response `200 OK`
```json
{
  "success": true,
  "message": "Profil berhasil diambil.",
  "data": {
    "id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "email": "wayan@gmail.com",
    "full_name": "Wayan Surya",
    "phone": "+6281234567890",
    "avatar_url": null,
    "is_verified": false,
    "is_active": true,
    "roles": ["guide"],
    "last_login_at": "2026-05-10T10:00:00Z",
    "created_at": "2026-05-01T08:00:00Z"
  }
}
```

#### Error Responses

| Scenario | Code | HTTP |
|----------|------|------|
| Missing Authorization header | `UNAUTHORISED` | 401 |
| Expired access token | `TOKEN_EXPIRED` | 401 |
| Invalid token | `TOKEN_INVALID` | 401 |

#### cURL
```bash
curl http://localhost:8001/api/v1/auth/me \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
```

---

### 7. Update Profile *(Protected)*

**`PUT /api/v1/auth/me`**

Updates allowed profile fields. All fields are optional — only provided fields are updated.

**Authentication required:** `Authorization: Bearer <access_token>`

#### Request Body (all fields optional)

| Field | Type | Validation |
|-------|------|-----------|
| `full_name` | string | min 2, max 255 chars |
| `phone` | string | Indonesian format `+62...` |
| `avatar_url` | string | valid URL |

```json
{
  "full_name": "Wayan Surya Dharma",
  "phone": "+6289876543210"
}
```

#### Response `200 OK`
```json
{
  "success": true,
  "message": "Profil berhasil diperbarui.",
  "data": { ... }
}
```

#### cURL
```bash
curl -X PUT http://localhost:8001/api/v1/auth/me \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"full_name": "Wayan Surya Dharma"}'
```

---

### 8. Change Password *(Protected)*

**`POST /api/v1/auth/change-password`**

Changes the user's password. After success, **all active sessions are revoked** — the user must log in again on all devices.

**Authentication required:** `Authorization: Bearer <access_token>`

#### Request Body

| Field | Type | Required | Validation |
|-------|------|----------|-----------|
| `current_password` | string | ✓ | Must match stored password |
| `new_password` | string | ✓ | min 8 chars, ≥1 uppercase, ≥1 digit, ≥1 special char |

```json
{
  "current_password": "MySecure1!",
  "new_password": "BetterSecure2@"
}
```

#### Response `200 OK`
```json
{
  "success": true,
  "message": "Password berhasil diubah. Silakan login kembali di semua perangkat.",
  "data": null
}
```

#### Error Responses

| Scenario | Code | HTTP |
|----------|------|------|
| Current password wrong | `INVALID_CREDENTIALS` | 401 |
| New password too weak | `PASSWORD_TOO_WEAK` | 422 |

#### cURL
```bash
curl -X POST http://localhost:8001/api/v1/auth/change-password \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"current_password": "MySecure1!", "new_password": "BetterSecure2@"}'
```

---

## Authentication Flow

```
1. POST /register  or  POST /login
        ↓
   Receive: access_token (15min) + refresh_token (7 days)
        ↓
2. Use access_token in Authorization header for all protected requests
        ↓
3. When access_token expires (401 TOKEN_EXPIRED):
   POST /refresh  with refresh_token
        ↓
   Receive: new access_token + new refresh_token
   ⚠️  Store the NEW refresh_token (old one is now revoked)
        ↓
4. POST /logout  with refresh_token  →  session ended
```

---

## Security Notes

- Access tokens use **HS256** signature — verify with `JWT_SECRET`
- Refresh tokens are **UUID v4** strings — treat like passwords
- Only the **SHA-256 hash** of each refresh token is stored in the database
- Refresh tokens are **one-time use** — a new one is issued on every refresh call
- Changing your password **revokes all sessions immediately**
- Login and register endpoints are **rate-limited to 5 req/min per IP**
