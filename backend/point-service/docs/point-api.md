# MaiMelali — Point Service API Reference

**Base URL:** `http://localhost:8002`  
**Version:** v1  
**Port:** 8002

All endpoints use `Content-Type: application/json`. Authenticated endpoints require an `Authorization: Bearer <token>` header obtained from the Auth Service.

---

## Authentication & Roles

| Role | Description |
|------|-------------|
| `guide` | Tour guide who earns and redeems points |
| `business_owner` | Business owner who grants points and processes redemptions |

---

## Standard Response Envelope

### Success
```json
{
  "success": true,
  "message": "Pesan sukses.",
  "data": { ... },
  "meta": {
    "timestamp": "2026-05-10T08:00:00Z",
    "version": "v1"
  }
}
```

### Error
```json
{
  "success": false,
  "message": "Pesan error.",
  "error": {
    "code": "ERROR_CODE",
    "details": []
  },
  "meta": {
    "timestamp": "2026-05-10T08:00:00Z",
    "version": "v1"
  }
}
```

### Validation Error
```json
{
  "success": false,
  "message": "Input tidak valid. Periksa kembali data yang kamu masukkan.",
  "error": {
    "code": "VALIDATION_ERROR",
    "details": [
      { "field": "points", "message": "nilai terlalu kecil (minimum 1)" }
    ]
  },
  "meta": { "timestamp": "...", "version": "v1" }
}
```

---

## Error Codes

| Code | HTTP Status | Description |
|------|------------|-------------|
| `UNAUTHORISED` | 401 | Missing or invalid token |
| `TOKEN_EXPIRED` | 401 | JWT has expired |
| `TOKEN_INVALID` | 401 | JWT signature invalid or malformed |
| `FORBIDDEN` | 403 | Correct role required |
| `NOT_FOUND` | 404 | Generic resource not found |
| `RULE_NOT_FOUND` | 404 | Point rule not found |
| `REDEMPTION_NOT_FOUND` | 404 | Redemption request not found |
| `VALIDATION_ERROR` | 422 | Request body validation failed |
| `POINTS_MUST_BE_POSITIVE` | 422 | Points value must be > 0 |
| `INSUFFICIENT_BALANCE` | 422 | Guide has fewer points than required |
| `SELF_EARN_NOT_ALLOWED` | 422 | Business owner cannot earn for themselves |
| `REDEMPTION_ALREADY_CLOSED` | 422 | Redemption is not in pending state |
| `RATE_LIMIT_EXCEEDED` | 429 | Too many requests |
| `INTERNAL_SERVER_ERROR` | 500 | Unexpected server error |

---

## Endpoints

### `GET /api/v1/health`

Health check. No authentication required.

**Response 200**
```json
{
  "success": true,
  "message": "Point service berjalan normal.",
  "data": { "service": "maimelali-point", "status": "ok" },
  "meta": { "timestamp": "...", "version": "v1" }
}
```

**cURL**
```bash
curl http://localhost:8002/api/v1/health
```

---

### `GET /api/v1/points/balance`

Returns the authenticated guide's total points and a breakdown per business.

**Auth:** `guide`

**Response 200**
```json
{
  "success": true,
  "message": "Berhasil mengambil saldo poin.",
  "data": {
    "guide_id": "550e8400-e29b-41d4-a716-446655440000",
    "total_points": 1200,
    "points_by_business": [
      {
        "business_id": "660e8400-e29b-41d4-a716-446655440001",
        "business_name": "",
        "points": 1200,
        "total_visits": 8
      }
    ]
  },
  "meta": { "timestamp": "...", "version": "v1" }
}
```

**cURL**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8002/api/v1/points/balance
```

---

### `GET /api/v1/points/balance/:business_id`

Returns the guide's points at a specific business.

**Auth:** `guide`  
**Path param:** `business_id` — UUID of the target business

**Response 200**
```json
{
  "success": true,
  "message": "Berhasil mengambil saldo poin di usaha ini.",
  "data": {
    "guide_id": "550e8400-e29b-41d4-a716-446655440000",
    "total_points": 300,
    "points_by_business": [
      {
        "business_id": "660e8400-e29b-41d4-a716-446655440001",
        "business_name": "",
        "points": 300,
        "total_visits": 0
      }
    ]
  },
  "meta": { "timestamp": "...", "version": "v1" }
}
```

**Errors:** `400 VALIDATION_ERROR` (invalid UUID)

**cURL**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8002/api/v1/points/balance/660e8400-e29b-41d4-a716-446655440001
```

---

### `GET /api/v1/points/transactions`

Returns the guide's full paginated transaction history across all businesses.

**Auth:** `guide`  
**Query params:**
| Param | Default | Description |
|-------|---------|-------------|
| `page` | 1 | Page number (1–10000) |
| `limit` | 20 | Items per page (1–100) |

**Response 200**
```json
{
  "success": true,
  "message": "Berhasil mengambil riwayat transaksi.",
  "data": {
    "transactions": [
      {
        "id": "...",
        "guide_id": "...",
        "business_id": "...",
        "transaction_type": "earn",
        "points": 100,
        "balance_after": 1200,
        "description": "Kunjungan tamu - 10 Mei 2026",
        "created_at": "2026-05-10T08:00:00Z"
      }
    ],
    "pagination": {
      "page": 1,
      "limit": 20,
      "total": 42,
      "total_pages": 3
    }
  },
  "meta": { "timestamp": "...", "version": "v1" }
}
```

**cURL**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8002/api/v1/points/transactions?page=1&limit=20"
```

---

### `GET /api/v1/points/transactions/:business_id`

Returns the guide's transaction history filtered to a specific business.

**Auth:** `guide`  
**Path param:** `business_id` — UUID  
**Query params:** same pagination as above

**cURL**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8002/api/v1/points/transactions/660e8400-e29b-41d4-a716-446655440001"
```

---

### `POST /api/v1/points/earn`

Credits points to a guide after a confirmed visit. The caller must be a business_owner and must **not** be the guide (self-earn is prohibited).

**Auth:** `business_owner`

**Request Body**
```json
{
  "guide_id":    "550e8400-e29b-41d4-a716-446655440000",
  "business_id": "660e8400-e29b-41d4-a716-446655440001",
  "points":      100,
  "visit_id":    null,
  "description": "Kunjungan tamu - 10 Mei 2026"
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `guide_id` | UUID | ✓ | Must differ from caller's ID |
| `business_id` | UUID | ✓ | |
| `points` | int | ✓ | Must be > 0 |
| `description` | string | ✓ | 1–500 chars |
| `visit_id` | UUID | — | Optional link to a visit record |

**Response 201**
```json
{
  "success": true,
  "message": "Poin berhasil ditambahkan.",
  "data": {
    "transaction": {
      "id": "...",
      "guide_id": "...",
      "business_id": "...",
      "transaction_type": "earn",
      "points": 100,
      "balance_after": 1300,
      "description": "Kunjungan tamu - 10 Mei 2026",
      "created_at": "2026-05-10T08:00:00Z"
    },
    "new_balance": 1300
  },
  "meta": { "timestamp": "...", "version": "v1" }
}
```

**Errors:** `422 SELF_EARN_NOT_ALLOWED`, `422 POINTS_MUST_BE_POSITIVE`, `422 VALIDATION_ERROR`

**cURL**
```bash
curl -X POST -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"guide_id":"550e8400-e29b-41d4-a716-446655440000","business_id":"660e8400-e29b-41d4-a716-446655440001","points":100,"description":"Kunjungan tamu - 10 Mei 2026"}' \
  http://localhost:8002/api/v1/points/earn
```

---

### `GET /api/v1/points/rules/:business_id`

Returns all non-deleted point rules for a business.

**Auth:** any authenticated role  
**Path param:** `business_id` — UUID

**Response 200**
```json
{
  "success": true,
  "message": "Berhasil mengambil rule poin.",
  "data": [
    {
      "id": "...",
      "business_id": "...",
      "points_per_visit": 100,
      "min_visits_for_reward": 5,
      "is_active": true,
      "description": "Program loyalitas standar",
      "created_at": "2026-05-01T00:00:00Z"
    }
  ],
  "meta": { "timestamp": "...", "version": "v1" }
}
```

**cURL**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  http://localhost:8002/api/v1/points/rules/660e8400-e29b-41d4-a716-446655440001
```

---

### `POST /api/v1/points/rules`

Creates a new point rule for a business.

**Auth:** `business_owner`

**Request Body**
```json
{
  "business_id":           "660e8400-e29b-41d4-a716-446655440001",
  "points_per_visit":      150,
  "min_visits_for_reward": 3,
  "description":           "Program loyalitas premium"
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `business_id` | UUID | ✓ | |
| `points_per_visit` | int | ✓ | Must be ≥ 1 |
| `min_visits_for_reward` | int | ✓ | Must be ≥ 1 |
| `description` | string | — | Max 500 chars |

**Response 201**
```json
{
  "success": true,
  "message": "Rule poin berhasil dibuat.",
  "data": {
    "id": "...",
    "business_id": "...",
    "points_per_visit": 150,
    "min_visits_for_reward": 3,
    "is_active": true,
    "description": "Program loyalitas premium",
    "created_by": "...",
    "created_at": "2026-05-10T08:00:00Z"
  },
  "meta": { "timestamp": "...", "version": "v1" }
}
```

**cURL**
```bash
curl -X POST -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"business_id":"660e8400-e29b-41d4-a716-446655440001","points_per_visit":150,"min_visits_for_reward":3,"description":"Program loyalitas premium"}' \
  http://localhost:8002/api/v1/points/rules
```

---

### `PUT /api/v1/points/rules/:id`

Updates an existing point rule. All fields are optional (partial update).

**Auth:** `business_owner`  
**Path param:** `id` — rule UUID

**Request Body** (all fields optional)
```json
{
  "points_per_visit":      200,
  "min_visits_for_reward": 5,
  "is_active":             false,
  "description":           "Diperbarui"
}
```

**Response 200**
```json
{
  "success": true,
  "message": "Rule poin berhasil diperbarui.",
  "data": { ... },
  "meta": { "timestamp": "...", "version": "v1" }
}
```

**Errors:** `404 RULE_NOT_FOUND`

---

### `POST /api/v1/points/redeem`

Guide submits a redemption request. Points are deducted **immediately** and the redemption enters `pending` status awaiting business owner approval.

**Auth:** `guide`

**Request Body**
```json
{
  "business_id": "660e8400-e29b-41d4-a716-446655440001",
  "points_used": 500,
  "reward_id":   null,
  "notes":       "Tukar dengan voucher makan"
}
```

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `business_id` | UUID | ✓ | |
| `points_used` | int | ✓ | Must be > 0 and ≤ balance at that business |
| `reward_id` | UUID | — | Optional reward catalogue link |
| `notes` | string | — | Max 500 chars |

**Response 201**
```json
{
  "success": true,
  "message": "Permintaan redeem berhasil dikirim. Menunggu persetujuan pemilik usaha.",
  "data": {
    "id": "...",
    "guide_id": "...",
    "business_id": "...",
    "points_used": 500,
    "status": "pending",
    "requested_at": "2026-05-10T08:00:00Z"
  },
  "meta": { "timestamp": "...", "version": "v1" }
}
```

**Errors:** `422 INSUFFICIENT_BALANCE`, `422 POINTS_MUST_BE_POSITIVE`

**cURL**
```bash
curl -X POST -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"business_id":"660e8400-e29b-41d4-a716-446655440001","points_used":500,"notes":"Tukar voucher"}' \
  http://localhost:8002/api/v1/points/redeem
```

---

### `GET /api/v1/points/redemptions`

Returns the authenticated guide's own redemption history.

**Auth:** `guide`  
**Query params:** `page`, `limit` (same defaults as transactions)

**Response 200**
```json
{
  "success": true,
  "message": "Berhasil mengambil riwayat redemption.",
  "data": {
    "redemptions": [
      {
        "id": "...",
        "guide_id": "...",
        "business_id": "...",
        "points_used": 500,
        "status": "approved",
        "requested_at": "2026-05-10T08:00:00Z",
        "processed_at": "2026-05-10T09:00:00Z"
      }
    ],
    "pagination": { "page": 1, "limit": 20, "total": 3, "total_pages": 1 }
  },
  "meta": { "timestamp": "...", "version": "v1" }
}
```

---

### `GET /api/v1/points/redemptions/incoming`

Returns redemption requests targeted at the specified business. Filterable by status.

**Auth:** `business_owner`  
**Query params:**

| Param | Required | Description |
|-------|----------|-------------|
| `business_id` | ✓ | UUID of the business |
| `status` | — | One of `pending`, `approved`, `rejected`, `completed` |
| `page` | — | Default 1 |
| `limit` | — | Default 20 |

**Response 200** — same shape as `GET /redemptions` above

**Errors:** `400 VALIDATION_ERROR` (missing `business_id` or invalid `status`)

**cURL**
```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8002/api/v1/points/redemptions/incoming?business_id=660e8400-e29b-41d4-a716-446655440001&status=pending"
```

---

### `PUT /api/v1/points/redemptions/:id/approve`

Business owner approves a pending redemption. The guide's points are already deducted; this simply confirms the redemption.

**Auth:** `business_owner`  
**Path param:** `id` — redemption UUID

**Request Body** (optional)
```json
{ "notes": "Disetujui — voucher makan telah disiapkan." }
```

**Response 200**
```json
{
  "success": true,
  "message": "Redemption berhasil disetujui.",
  "data": {
    "id": "...",
    "status": "approved",
    "processed_by": "...",
    ...
  },
  "meta": { "timestamp": "...", "version": "v1" }
}
```

**Errors:** `404 REDEMPTION_NOT_FOUND`, `422 REDEMPTION_ALREADY_CLOSED`

**cURL**
```bash
curl -X PUT -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"notes":"Disetujui"}' \
  http://localhost:8002/api/v1/points/redemptions/REDEMPTION_UUID/approve
```

---

### `PUT /api/v1/points/redemptions/:id/reject`

Business owner rejects a pending redemption. The guide's deducted points are **refunded** via an `adjustment` transaction.

**Auth:** `business_owner`  
**Path param:** `id` — redemption UUID

**Request Body** (optional)
```json
{ "notes": "Stok hadiah habis." }
```

**Response 200**
```json
{
  "success": true,
  "message": "Redemption ditolak. Poin guide telah dikembalikan.",
  "data": {
    "id": "...",
    "status": "rejected",
    "processed_by": "...",
    ...
  },
  "meta": { "timestamp": "...", "version": "v1" }
}
```

**Errors:** `404 REDEMPTION_NOT_FOUND`, `422 REDEMPTION_ALREADY_CLOSED`

**cURL**
```bash
curl -X PUT -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"notes":"Stok habis"}' \
  http://localhost:8002/api/v1/points/redemptions/REDEMPTION_UUID/reject
```

---

## Business Rules

1. **Self-earn prohibition** — A business_owner cannot credit points to their own guide account.
2. **Per-business balance** — Redemptions are validated against the guide's balance *at that specific business*, not total balance.
3. **Immediate deduction** — Points are deducted at redeem time, not at approval time. Rejection triggers a full refund.
4. **Advisory lock** — All balance mutations (`earn`, `redeem`, `refund`) acquire a per-guide advisory lock inside a database transaction to prevent race conditions.
5. **Immutable transactions** — `point_transactions` rows are never deleted or updated; all corrections are explicit `adjustment` entries.
6. **Balance snapshot** — Every transaction stores `balance_after` (guide's total balance), enabling O(1) balance reads.

---

## Pagination

All list endpoints support `?page=1&limit=20`. Limits are clamped to `[1, 100]`. Page is clamped to `[1, 10000]`.

```json
"pagination": {
  "page":        1,
  "limit":       20,
  "total":       87,
  "total_pages": 5
}
```

---

*Last updated: 2026-05-10*
