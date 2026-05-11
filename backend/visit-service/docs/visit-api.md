# MaiMelali — Visit Service API

**Base URL:** `http://localhost:8004/api/v1`  
**Port:** 8004  
**Authentication:** `Authorization: Bearer <JWT>` on every protected endpoint

---

## Table of Contents

1. [Standard Response Envelope](#standard-response-envelope)
2. [Error Codes](#error-codes)
3. [Pagination](#pagination)
4. [QR Code Flow](#qr-code-flow)
5. [Fraud Prevention](#fraud-prevention)
6. [Inter-Service Communication](#inter-service-communication)
7. [Health](#health)
8. [QR Code Endpoints](#qr-code-endpoints)
9. [Visit Endpoints](#visit-endpoints)
10. [Statistics Endpoints](#statistics-endpoints)
11. [Role Reference](#role-reference)

---

## Standard Response Envelope

All responses share a consistent envelope identical to the Auth, Point, and Business services.

### Success

```json
{
  "success": true,
  "message": "Pesan sukses dalam Bahasa Indonesia",
  "data": { ... },
  "meta": { "page": 1, "per_page": 10, "total": 42 }
}
```

`meta` is only present on paginated list responses.

### Error

```json
{
  "success": false,
  "error": {
    "code": "QR_NOT_FOUND",
    "message": "QR code tidak ditemukan"
  }
}
```

---

## Error Codes

| Code | HTTP | Description |
|------|------|-------------|
| `UNAUTHORIZED` | 401 | Missing, invalid, or expired JWT |
| `FORBIDDEN` | 403 | Role not permitted for this action |
| `QR_NOT_FOUND` | 404 | QR code ID or code string not found |
| `QR_INACTIVE` | 422 | QR code has been deactivated |
| `QR_EXPIRED` | 422 | QR code has passed its expiry date |
| `QR_NOT_OWNER` | 403 | Caller does not own the business that owns this QR |
| `DUPLICATE_SCAN` | 422 | Guide scanned the same QR within the 1-hour cooldown window |
| `GUIDE_NOT_REGISTERED` | 422 | Guide has no active link to this business |
| `VISIT_NOT_FOUND` | 404 | Visit ID does not exist |
| `VISIT_NOT_OWNER` | 403 | Caller does not own the business this visit belongs to |
| `VISIT_ALREADY_CLOSED` | 422 | Visit is already confirmed or rejected |
| `POINT_SERVICE_UNAVAILABLE` | — | Point Service down (non-fatal; logged but visit still recorded) |
| `VALIDATION_ERROR` | 422 | Request body failed validation |
| `INTERNAL_ERROR` | 500 | Unexpected server error |

---

## Pagination

List endpoints accept query parameters:

| Parameter | Default | Description |
|-----------|---------|-------------|
| `page` | `1` | Page number (1-based) |
| `per_page` | `10` | Items per page (max 100) |

Response includes:

```json
"meta": { "page": 1, "per_page": 10, "total": 45 }
```

---

## QR Code Flow

```
Business Owner                Visit Service              Guide's App
     │                              │                         │
     │── POST /qr/generate/:biz ──►│                         │
     │◄─ { qr_id, code, base64 } ──│                         │
     │   (display QR image)        │                         │
     │                              │                         │
     │                              │◄── GET /qr/scan/:code ──│
     │                              │── { valid, business } ──►│
     │                              │   (preview — no visit)  │
     │                              │                         │
     │                              │◄── POST /visits/scan ───│
     │                              │   { qr_code, offer_id } │
     │                              │                         │
     │                              │── validate QR ──────────│
     │                              │── check guide active ───│
     │                              │── check duplicate ──────│
     │                              │── insert visit ─────────│
     │                              │── call Point Service ───►│
     │                              │◄─ { new_balance } ───────│
     │                              │── { visit_id, points } ─►│
```

1. Business owner generates a QR code via `POST /qr/generate/:business_id`. The response contains the code and a base64 PNG image to display.
2. Guides scan the QR with their app. They can preview it first with `GET /qr/scan/:code` (no visit recorded).
3. To record a visit, guides POST to `/visits/scan` with the `qr_code` string.
4. Visit Service validates the QR, checks the guide's active link to the business, enforces the duplicate-scan window, inserts the visit, then calls Point Service to award points.
5. If the Point Service is unavailable, the visit is still recorded — points can be synced manually.

---

## Fraud Prevention

### Duplicate Scan Protection

A guide may not scan the **same QR code** more than once per hour. The check is performed via a database query before inserting the visit:

```sql
SELECT EXISTS (
    SELECT 1 FROM visits
    WHERE guide_id = $1
      AND qr_code_id = $2
      AND visit_date > NOW() - '1 hour'::interval
      AND deleted_at IS NULL
)
```

If this returns `true`, the API returns `422 DUPLICATE_SCAN`.

### Guide Registration Enforcement

Guides may only scan QR codes for businesses where they have an `active` link in `guide_business_links`. Scanning a QR for an unlinked business returns `422 GUIDE_NOT_REGISTERED`.

### Device and IP Logging

Every visit stores:
- `ip_address` — the client IP extracted by Gin's `ClientIP()`
- `device_info` — the `User-Agent` header

These fields are available for offline fraud analysis but are not exposed in the public API.

### QR Expiry

QR codes may have an optional `expires_at` timestamp. Scanning an expired code returns `422 QR_EXPIRED`. Business owners can also manually deactivate any code via `PUT /qr/:qr_id/deactivate`, which returns `422 QR_INACTIVE` on subsequent scans.

---

## Inter-Service Communication

### Point Service — `POST /api/v1/points/earn`

After a visit is recorded, Visit Service calls Point Service to credit the guide's balance:

```go
type EarnPointsRequest struct {
    GuideID     string `json:"guide_id"`
    BusinessID  string `json:"business_id"`
    Points      int    `json:"points"`
    VisitID     string `json:"visit_id"`
    Description string `json:"description"`
}
```

**Timeout:** 5 seconds (`http.Client{Timeout: 5 * time.Second}`)

**Failure handling:** If Point Service returns an error or times out, the error is logged at `ERROR` level but the visit response is still `201 Created`. Points can be reconciled later from the `visits` table.

### Business Service — `GET /api/v1/businesses/:id`

Used to:
1. Fetch `BusinessSummary` (name, category, city) for visit responses.
2. Verify `owner_id == caller_id` for QR and visit management operations.

**Timeout:** 5 seconds

---

## Health

### GET /health

Public endpoint. No authentication required.

**Response 200**

```json
{
  "success": true,
  "message": "Visit service berjalan normal.",
  "data": {
    "service": "maimelali-visit",
    "status": "ok"
  }
}
```

---

## QR Code Endpoints

### POST /qr/generate/:business_id

Generate a new QR code for a business. **Requires role: `business_owner`**

**Path Parameter:** `business_id` — UUID of the business

**Request Body (optional):**

```json
{
  "expires_at": "2026-12-31T23:59:59Z"
}
```

Omit `expires_at` for a non-expiring code.

**Response 201**

```json
{
  "success": true,
  "message": "QR Code berhasil dibuat",
  "data": {
    "qr_id": "550e8400-e29b-41d4-a716-446655440000",
    "business_id": "...",
    "code": "mai-k9xP2mNqR4vL",
    "qr_image_base64": "data:image/png;base64,iVBORw0KGgo...",
    "expires_at": null,
    "is_active": true
  }
}
```

The `qr_image_base64` is a 256×256 PNG encoded as a data URI. Embed directly in an `<img>` tag or display via React Native `Image`.

**cURL**

```bash
curl -X POST http://localhost:8004/api/v1/qr/generate/$BIZ_ID \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"expires_at": null}'
```

---

### GET /qr/:business_id

List all QR codes for a business. **Requires role: `business_owner`**

**Response 200**

```json
{
  "success": true,
  "message": "Daftar QR code",
  "data": [
    {
      "id": "...",
      "business_id": "...",
      "code": "mai-k9xP2mNqR4vL",
      "is_active": true,
      "expires_at": null,
      "scan_count": 42,
      "created_by": "...",
      "created_at": "2026-01-15T08:00:00Z",
      "updated_at": "2026-01-15T08:00:00Z"
    }
  ]
}
```

---

### PUT /qr/:qr_id/deactivate

Deactivate a QR code. **Requires role: `business_owner`**

**Response 200**

```json
{
  "success": true,
  "message": "QR Code berhasil dinonaktifkan",
  "data": { "message": "QR Code berhasil dinonaktifkan" }
}
```

**Response 403** — caller is not the owner of the business this QR belongs to.

---

### GET /qr/scan/:code

Validate a QR code and preview business info **without** recording a visit. **Requires role: `guide`**

**Path Parameter:** `code` — the `mai-xxxxx` string, e.g. `mai-k9xP2mNqR4vL`

**Response 200**

```json
{
  "success": true,
  "message": "QR code valid",
  "data": {
    "valid": true,
    "code": "mai-k9xP2mNqR4vL",
    "business": {
      "id": "...",
      "name": "Spa Seminyak Bali",
      "category": "spa",
      "city": "Seminyak"
    },
    "expires_at": null,
    "scan_count": 42
  }
}
```

**Response 404** — code not found → `QR_NOT_FOUND`  
**Response 422** — expired → `QR_EXPIRED`  
**Response 422** — inactive → `QR_INACTIVE`

---

## Visit Endpoints

### POST /visits/scan

Record a visit from a QR scan. **Requires role: `guide`**

**Request Body**

```json
{
  "qr_code": "mai-k9xP2mNqR4vL",
  "offer_id": "550e8400-e29b-41d4-a716-446655440001",
  "notes": "Tamu dari hotel Kuta"
}
```

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `qr_code` | string | ✓ | The `mai-xxxxx` code from the QR |
| `offer_id` | UUID | ✗ | Optional: link this visit to an offer |
| `notes` | string | ✗ | Optional guide notes |

**Response 201**

```json
{
  "success": true,
  "message": "Kunjungan berhasil dicatat!",
  "data": {
    "visit_id": "...",
    "business": {
      "id": "...",
      "name": "Spa Seminyak Bali",
      "category": "spa",
      "city": "Seminyak"
    },
    "points_earned": 100,
    "total_points": 2550,
    "visit_date": "2026-05-11T10:00:00Z",
    "status": "confirmed",
    "message": "Selamat! Kamu mendapat 100 poin dari Spa Seminyak Bali"
  }
}
```

**Error cases:**

| Condition | Code | HTTP |
|-----------|------|------|
| Code not found | `QR_NOT_FOUND` | 404 |
| QR deactivated | `QR_INACTIVE` | 422 |
| QR expired | `QR_EXPIRED` | 422 |
| Guide not linked | `GUIDE_NOT_REGISTERED` | 422 |
| Scanned within 1 hour | `DUPLICATE_SCAN` | 422 |

**cURL**

```bash
curl -X POST http://localhost:8004/api/v1/visits/scan \
  -H "Authorization: Bearer $GUIDE_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"qr_code": "mai-k9xP2mNqR4vL"}'
```

---

### GET /visits

List visit history for the authenticated guide. **Requires role: `guide`**

**Query Parameters:** `page`, `per_page`

**Response 200**

```json
{
  "success": true,
  "message": "Riwayat kunjungan",
  "data": [
    {
      "id": "...",
      "guide_id": "...",
      "business_id": "...",
      "qr_code_id": "...",
      "points_earned": 100,
      "visit_date": "2026-05-11T10:00:00Z",
      "status": "confirmed",
      "notes": null
    }
  ],
  "meta": { "page": 1, "per_page": 10, "total": 45 }
}
```

---

### GET /visits/business/:business_id

List visits for a specific business. **Requires role: `business_owner`**

**Response 200** — same structure as GET /visits with business-scoped data.

---

### PUT /visits/:id/confirm

Manually confirm a pending visit. **Requires role: `business_owner`**

> Note: Visits recorded via QR scan are auto-confirmed. This endpoint is for manually created or disputed visits.

**Response 200**

```json
{
  "success": true,
  "message": "Kunjungan berhasil dikonfirmasi",
  "data": { /* Visit object with status: confirmed */ }
}
```

**Response 422** — `VISIT_ALREADY_CLOSED` if already confirmed/rejected.

---

### PUT /visits/:id/reject

Reject a pending visit. **Requires role: `business_owner`**

**Response 200**

```json
{
  "success": true,
  "message": "Kunjungan berhasil ditolak",
  "data": { /* Visit object with status: rejected */ }
}
```

---

## Statistics Endpoints

### GET /visits/stats

Aggregated visit statistics for the authenticated guide. **Requires role: `guide`**

**Response 200**

```json
{
  "success": true,
  "message": "Statistik kunjungan",
  "data": {
    "total_visits": 45,
    "total_points_earned": 4500,
    "visits_this_month": 12,
    "points_this_month": 1200,
    "top_businesses": [
      {
        "business_id": "...",
        "business_name": "Spa Seminyak",
        "visit_count": 15,
        "points_earned": 1500
      }
    ]
  }
}
```

Stats exclude rejected visits. `top_businesses` lists up to 5 businesses sorted by visit count.

---

### GET /visits/stats/:business_id

Aggregated visit statistics for a business. **Requires role: `business_owner`**

**Response 200**

```json
{
  "success": true,
  "message": "Statistik kunjungan bisnis",
  "data": {
    "business_id": "...",
    "total_visits": 127,
    "visits_this_month": 23,
    "total_points_given": 12700,
    "unique_guides": 8,
    "top_guides": [
      {
        "guide_id": "...",
        "visit_count": 20,
        "points_earned": 2000
      }
    ]
  }
}
```

---

## Role Reference

| Role | Allowed actions |
|------|----------------|
| `business_owner` | Generate QR, list QR, deactivate QR, list business visits, confirm/reject visits, view business stats |
| `guide` | Validate QR (preview), scan QR (record visit), list own visits, view own stats |

Requests with the wrong role return `403 FORBIDDEN`. Requests without a valid JWT return `401 UNAUTHORIZED`.
