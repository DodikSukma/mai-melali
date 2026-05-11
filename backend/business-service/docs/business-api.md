# MaiMelali — Business Service API

**Base URL:** `http://localhost:8003/api/v1`  
**Port:** 8003  
**Authentication:** `Authorization: Bearer <JWT>` on every protected endpoint

---

## Table of Contents

1. [Standard Response Envelope](#standard-response-envelope)
2. [Error Codes](#error-codes)
3. [Pagination](#pagination)
4. [Health](#health)
5. [Business Endpoints](#business-endpoints)
6. [Guide–Business Link Endpoints](#guidebusiness-link-endpoints)
7. [Reward Endpoints](#reward-endpoints)
8. [Offer Endpoints](#offer-endpoints)
9. [Business Rules](#business-rules)
10. [Role Reference](#role-reference)

---

## Standard Response Envelope

All responses share a consistent structure.

### Success

```json
{
  "success": true,
  "data": { ... },
  "meta": {
    "page": 1,
    "per_page": 10,
    "total": 42
  }
}
```

`meta` is present only on paginated list responses.

### Error

```json
{
  "success": false,
  "error": {
    "code": "BUSINESS_NOT_FOUND",
    "message": "Bisnis tidak ditemukan"
  }
}
```

---

## Error Codes

| Code | HTTP | Description |
|------|------|-------------|
| `UNAUTHORIZED` | 401 | Missing or invalid JWT |
| `FORBIDDEN` | 403 | Role not allowed for this action |
| `BUSINESS_NOT_FOUND` | 404 | Business ID does not exist |
| `NOT_BUSINESS_OWNER` | 403 | Caller does not own the business |
| `GUIDE_ALREADY_LINKED` | 409 | Guide–business link already exists |
| `SELF_INVITE` | 422 | Business owner cannot invite themselves |
| `LINK_NOT_FOUND` | 404 | Guide–business link does not exist |
| `ALREADY_PENDING` | 409 | A pending link already exists |
| `REWARD_NOT_FOUND` | 404 | Reward ID does not exist |
| `OFFER_NOT_FOUND` | 404 | Offer ID does not exist |
| `INVALID_DATE_RANGE` | 422 | end_date is before start_date |
| `OFFER_FULL` | 409 | Offer has reached max_participants |
| `INVALID_OFFER_TYPE` | 422 | offer_type is not visits/points/both |
| `MISSING_TARGET` | 422 | Required target field for offer_type is absent |
| `VALIDATION_ERROR` | 422 | Request body failed validation |
| `INTERNAL_ERROR` | 500 | Unexpected server error |

---

## Pagination

List endpoints accept query parameters:

| Parameter | Default | Description |
|-----------|---------|-------------|
| `page` | `1` | Page number (1-based) |
| `per_page` | `10` | Items per page (max 100) |

Response includes a `meta` object:

```json
"meta": {
  "page": 1,
  "per_page": 10,
  "total": 42
}
```

---

## Health

### GET /health

Public endpoint. Returns service health status.

**Response 200**

```json
{
  "success": true,
  "data": {
    "status": "ok",
    "service": "business-service",
    "version": "1.0.0"
  }
}
```

---

## Business Endpoints

### GET /businesses

List all active businesses. Accessible by any authenticated user.

**Query Parameters**

| Name | Type | Description |
|------|------|-------------|
| `category` | string | Filter by category: `spa`, `restaurant`, `activity`, `souvenir`, `transport`, `other` |
| `page` | int | Page number |
| `per_page` | int | Items per page |

**Response 200**

```json
{
  "success": true,
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "owner_id": "...",
      "name": "Spa Bali Indah",
      "description": "Spa tradisional Bali di jantung Ubud",
      "category": "spa",
      "address": "Jl. Monkey Forest No. 12",
      "city": "Ubud",
      "phone": "+62812345678",
      "email": "info@spabaliindah.com",
      "website": "https://spabaliindah.com",
      "logo_url": null,
      "is_active": true,
      "is_verified": false,
      "total_guides": 3,
      "total_visits": 127,
      "created_at": "2026-01-15T08:00:00Z",
      "updated_at": "2026-01-15T08:00:00Z"
    }
  ],
  "meta": { "page": 1, "per_page": 10, "total": 1 }
}
```

**cURL**

```bash
curl -H "Authorization: Bearer $TOKEN" \
  "http://localhost:8003/api/v1/businesses?category=spa&page=1&per_page=10"
```

---

### GET /businesses/:id

Get a single business by ID. Accessible by any authenticated user.

**Response 200**

```json
{
  "success": true,
  "data": { /* Business object */ }
}
```

**Response 404**

```json
{
  "success": false,
  "error": { "code": "BUSINESS_NOT_FOUND", "message": "Bisnis tidak ditemukan" }
}
```

---

### POST /businesses

Create a new business. **Requires role: `business_owner`**

**Request Body**

```json
{
  "name": "Spa Bali Indah",
  "description": "Spa tradisional Bali di jantung Ubud",
  "category": "spa",
  "address": "Jl. Monkey Forest No. 12",
  "city": "Ubud",
  "phone": "+62812345678",
  "email": "info@spabaliindah.com",
  "website": "https://spabaliindah.com",
  "logo_url": null
}
```

| Field | Type | Required | Validation |
|-------|------|----------|------------|
| `name` | string | ✓ | 1–255 characters |
| `category` | string | ✓ | One of: spa, restaurant, activity, souvenir, transport, other |
| `address` | string | ✓ | Non-empty |
| `city` | string | ✓ | Non-empty |
| `phone` | string | ✓ | Non-empty |
| `email` | string | ✓ | Valid email format |
| `description` | string | ✗ | Optional |
| `website` | string | ✗ | Optional |
| `logo_url` | string | ✗ | Optional |

**Response 201**

```json
{
  "success": true,
  "data": { /* Created Business object */ }
}
```

**cURL**

```bash
curl -X POST http://localhost:8003/api/v1/businesses \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Spa Bali Indah",
    "category": "spa",
    "address": "Jl. Monkey Forest No. 12",
    "city": "Ubud",
    "phone": "+62812345678",
    "email": "info@spabaliindah.com"
  }'
```

---

### GET /businesses/my

List businesses owned by the authenticated user. **Requires role: `business_owner`**

**Query Parameters:** `page`, `per_page`

**Response 200**

```json
{
  "success": true,
  "data": [ /* Array of Business objects */ ],
  "meta": { "page": 1, "per_page": 10, "total": 2 }
}
```

---

### PUT /businesses/:id

Update a business. **Requires role: `business_owner`** and caller must be the owner.

All fields are optional (PATCH semantics in a PUT envelope):

```json
{
  "name": "Nama Baru Spa",
  "description": "Deskripsi diperbarui",
  "phone": "+62899999999"
}
```

**Response 200**

```json
{
  "success": true,
  "data": { /* Updated Business object */ }
}
```

**Response 403**

```json
{
  "success": false,
  "error": { "code": "NOT_BUSINESS_OWNER", "message": "Anda bukan pemilik bisnis ini" }
}
```

---

### DELETE /businesses/:id

Soft-delete a business. **Requires role: `business_owner`** and caller must be the owner.

**Response 200**

```json
{
  "success": true,
  "data": { "message": "Bisnis berhasil dihapus" }
}
```

---

## Guide–Business Link Endpoints

### POST /businesses/:id/invite

Invite a guide to join this business. **Requires role: `business_owner`**

**Request Body**

```json
{
  "guide_id": "550e8400-e29b-41d4-a716-446655440001"
}
```

**Response 201**

```json
{
  "success": true,
  "data": {
    "id": "...",
    "guide_id": "550e8400-e29b-41d4-a716-446655440001",
    "business_id": "...",
    "status": "pending",
    "invited_by": "...",
    "joined_at": null,
    "total_visits": 0,
    "total_points_earned": 0,
    "created_at": "2026-01-15T08:00:00Z"
  }
}
```

**Response 422**

```json
{
  "success": false,
  "error": { "code": "SELF_INVITE", "message": "Pemilik bisnis tidak bisa mengundang dirinya sendiri" }
}
```

**Response 409**

```json
{
  "success": false,
  "error": { "code": "GUIDE_ALREADY_LINKED", "message": "Guide sudah terhubung dengan bisnis ini" }
}
```

---

### POST /guides/join

Guide self-joins (requests to join) a business. **Requires role: `guide`**

**Request Body**

```json
{
  "business_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

**Response 201**

```json
{
  "success": true,
  "data": { /* GuideBusiness link object with status: pending */ }
}
```

---

### PUT /businesses/:id/guides/:link_id/status

Update guide link status (approve/reject/deactivate). **Requires role: `business_owner`**

**Request Body**

```json
{
  "status": "active"
}
```

Valid statuses: `active`, `inactive`, `pending`

**Response 200**

```json
{
  "success": true,
  "data": { /* Updated GuideBusiness link */ }
}
```

---

### GET /businesses/:id/guides

List all guides linked to this business. Accessible by any authenticated user.

**Response 200**

```json
{
  "success": true,
  "data": [
    {
      "id": "...",
      "guide_id": "...",
      "business_id": "...",
      "status": "active",
      "invited_by": "...",
      "joined_at": "2026-02-01T09:00:00Z",
      "total_visits": 15,
      "total_points_earned": 1500,
      "created_at": "2026-01-20T08:00:00Z"
    }
  ],
  "meta": { "page": 1, "per_page": 10, "total": 3 }
}
```

---

### GET /guides/my/businesses

List all businesses the authenticated guide is linked to. **Requires role: `guide`**

**Response 200**

```json
{
  "success": true,
  "data": [ /* Array of GuideBusiness link objects */ ],
  "meta": { "page": 1, "per_page": 10, "total": 2 }
}
```

---

## Reward Endpoints

### GET /businesses/:id/rewards

List rewards for a business. Accessible by any authenticated user.

**Response 200**

```json
{
  "success": true,
  "data": [
    {
      "id": "...",
      "business_id": "...",
      "name": "Voucher Makan Rp 150.000",
      "description": "Voucher makan untuk guide setia",
      "points_required": 500,
      "stock": 20,
      "is_active": true,
      "valid_until": null,
      "image_url": null,
      "created_by": "...",
      "created_at": "2026-01-15T08:00:00Z",
      "updated_at": "2026-01-15T08:00:00Z"
    }
  ],
  "meta": { "page": 1, "per_page": 10, "total": 1 }
}
```

---

### POST /businesses/:id/rewards

Create a reward for a business. **Requires role: `business_owner`** and caller must be the owner.

**Request Body**

```json
{
  "name": "Voucher Makan Rp 150.000",
  "description": "Voucher makan untuk guide setia",
  "points_required": 500,
  "stock": 20,
  "valid_until": "2026-12-31T23:59:59Z"
}
```

| Field | Type | Required | Validation |
|-------|------|----------|------------|
| `name` | string | ✓ | Non-empty |
| `points_required` | int | ✓ | > 0 |
| `description` | string | ✗ | Optional |
| `stock` | int | ✗ | Optional, ≥ 0 |
| `valid_until` | datetime | ✗ | Optional |
| `image_url` | string | ✗ | Optional |

**Response 201**

```json
{
  "success": true,
  "data": { /* Created Reward object */ }
}
```

**cURL**

```bash
curl -X POST http://localhost:8003/api/v1/businesses/$BIZ_ID/rewards \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Voucher Makan Rp 150.000",
    "points_required": 500,
    "stock": 20
  }'
```

---

### DELETE /businesses/:id/rewards/:reward_id

Soft-delete a reward. **Requires role: `business_owner`** and caller must be the owner.

**Response 200**

```json
{
  "success": true,
  "data": { "message": "Reward berhasil dihapus" }
}
```

---

## Offer Endpoints

### GET /offers

List all active offers (across all businesses). **Requires role: `guide`**

**Query Parameters**

| Name | Type | Description |
|------|------|-------------|
| `category` | string | Filter by business category |
| `page` | int | Page number |
| `per_page` | int | Items per page |

**Response 200**

```json
{
  "success": true,
  "data": [
    {
      "id": "...",
      "business_id": "...",
      "title": "Bawa 10 Tamu, Dapat Voucher!",
      "description": null,
      "offer_type": "visits",
      "target_visits": 10,
      "target_points": null,
      "reward_description": "Voucher makan Rp 150.000",
      "reward_id": null,
      "points_per_visit": 100,
      "is_active": true,
      "start_date": "2026-01-01T00:00:00Z",
      "end_date": "2026-12-31T23:59:59Z",
      "max_participants": null,
      "current_participants": 3,
      "image_url": null,
      "created_by": "...",
      "created_at": "2026-01-01T00:00:00Z",
      "updated_at": "2026-01-01T00:00:00Z",
      "business": {
        "id": "...",
        "name": "Spa Bali Indah",
        "category": "spa",
        "city": "Ubud",
        "logo_url": null
      },
      "days_remaining": 234
    }
  ],
  "meta": { "page": 1, "per_page": 10, "total": 5 }
}
```

`days_remaining` is computed at query time as `floor((end_date - now) / 24h)`, minimum 0. It is `null` when `end_date` is null.

---

### GET /offers/:id

Get a single offer by ID. Accessible by any authenticated user.

**Response 200**

```json
{
  "success": true,
  "data": { /* Offer object */ }
}
```

**Response 404**

```json
{
  "success": false,
  "error": { "code": "OFFER_NOT_FOUND", "message": "Penawaran tidak ditemukan" }
}
```

---

### GET /businesses/:id/offers

List offers for a specific business. Accessible by any authenticated user.

**Response 200**

```json
{
  "success": true,
  "data": [ /* Array of Offer objects */ ],
  "meta": { "page": 1, "per_page": 10, "total": 2 }
}
```

---

### POST /businesses/:id/offers

Create an offer for a business. **Requires role: `business_owner`** and caller must be the owner.

**Request Body**

```json
{
  "title": "Bawa 10 Tamu, Dapat Voucher!",
  "description": "Ajak tamu ke spa kami minimal 10 kali",
  "offer_type": "visits",
  "target_visits": 10,
  "reward_description": "Voucher makan Rp 150.000",
  "points_per_visit": 100,
  "start_date": "2026-01-01T00:00:00Z",
  "end_date": "2026-12-31T23:59:59Z",
  "max_participants": 50
}
```

| Field | Type | Required | Validation |
|-------|------|----------|------------|
| `title` | string | ✓ | Non-empty |
| `offer_type` | string | ✓ | `visits`, `points`, or `both` |
| `reward_description` | string | ✓ | Non-empty |
| `start_date` | datetime | ✓ | Must be before end_date |
| `target_visits` | int | if `visits` or `both` | > 0 |
| `target_points` | int | if `points` or `both` | > 0 |
| `points_per_visit` | int | ✗ | Default: 100 |
| `end_date` | datetime | ✗ | Must be after start_date |
| `max_participants` | int | ✗ | Optional cap |
| `description` | string | ✗ | Optional |
| `image_url` | string | ✗ | Optional |
| `reward_id` | UUID | ✗ | Optional linked Reward |

**Offer type rules:**

| `offer_type` | Required fields |
|---|---|
| `visits` | `target_visits` |
| `points` | `target_points` |
| `both` | `target_visits` AND `target_points` |

**Response 201**

```json
{
  "success": true,
  "data": { /* Created Offer object */ }
}
```

**Response 422 — invalid date range**

```json
{
  "success": false,
  "error": { "code": "INVALID_DATE_RANGE", "message": "Tanggal akhir harus setelah tanggal mulai" }
}
```

**cURL**

```bash
curl -X POST http://localhost:8003/api/v1/businesses/$BIZ_ID/offers \
  -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "title": "Bawa 10 Tamu, Dapat Voucher!",
    "offer_type": "visits",
    "target_visits": 10,
    "reward_description": "Voucher makan Rp 150.000",
    "start_date": "2026-01-01T00:00:00Z",
    "end_date": "2026-12-31T23:59:59Z"
  }'
```

---

### DELETE /businesses/:id/offers/:offer_id

Soft-delete an offer. **Requires role: `business_owner`** and caller must be the owner.

**Response 200**

```json
{
  "success": true,
  "data": { "message": "Penawaran berhasil dihapus" }
}
```

---

## Business Rules

### Ownership Enforcement

Every write operation on a business resource verifies `caller_id == business.owner_id`. A mismatch returns `403 NOT_BUSINESS_OWNER`.

### Guide–Business Links

- A guide may not be linked to the same business more than once. Attempting to re-link returns `409 GUIDE_ALREADY_LINKED`.
- A business owner may not invite themselves (`422 SELF_INVITE`).
- A link transitions through states: `pending` → `active` → `inactive`. Status updates are controlled by the business owner.

### Offer Participant Cap

When `max_participants` is set, every successful visitor claim atomically increments `current_participants`. Once `current_participants >= max_participants` the offer is automatically set to `is_active = false`. Attempting to join a full offer returns `409 OFFER_FULL`.

### Soft Deletes

All resources use `deleted_at` soft deletion. Deleted records are excluded from all queries via partial indexes. Soft-deleted businesses, rewards, and offers are invisible to API consumers.

### Category Values

Valid business categories: `spa`, `restaurant`, `activity`, `souvenir`, `transport`, `other`.

### Offer Type Validation

- `visits` — requires `target_visits > 0`
- `points` — requires `target_points > 0`
- `both` — requires both `target_visits > 0` and `target_points > 0`

Invalid type → `422 INVALID_OFFER_TYPE`. Missing required target → `422 MISSING_TARGET`.

---

## Role Reference

| Role | Can do |
|------|--------|
| `business_owner` | Create/update/delete own businesses, rewards, offers; invite guides; approve/reject guide links |
| `guide` | Browse businesses, offers; join businesses; view rewards; claim offers |
| Both | View any business, offer, reward, guide list |

JWT roles are validated from the `roles` claim. A request with the wrong role returns `403 FORBIDDEN`.
