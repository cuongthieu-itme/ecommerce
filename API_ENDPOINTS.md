# API Endpoints - eCommerce Backend

Tổng hợp đầy đủ các API endpoints của hệ thống eCommerce.

## Base URL
```
http://localhost:8080
```

## Authentication

Tất cả endpoints yêu cầu authentication cần header:
```
Authorization: Bearer {access_token}
```

---

## 📋 Table of Contents
- [Health & Monitoring](#health--monitoring)
- [Authentication](#authentication-endpoints)
- [Users](#users)
- [Categories](#categories)
- [Products](#products)
- [Orders](#orders)
- [Payments](#payments)

---

## Health & Monitoring

### 1. Health Check
```http
GET /healthz
```
Kiểm tra service có hoạt động không.

**Response:**
```json
{
  "status": "ok"
}
```

### 2. Readiness Check
```http
GET /readyz
```
Kiểm tra service sẵn sàng nhận request (bao gồm database connection).

**Response:**
```json
{
  "status": "ready",
  "database": "connected"
}
```

### 3. Metrics
```http
GET /metrics
```
Prometheus metrics endpoint.

---

## Authentication Endpoints

### 1. Register
```http
POST /api/v1/register
```

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123"
}
```

**Validation:**
- `name`: required, min 2, max 100 characters
- `email`: required, valid email format
- `password`: required, min 6 characters

**Response (201):**
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "token_type": "Bearer",
    "expires_in": 900,
    "user": {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "John Doe",
      "email": "john@example.com",
      "role": "user",
      "created_at": "2025-01-01T00:00:00Z",
      "updated_at": "2025-01-01T00:00:00Z"
    }
  }
}
```

### 2. Login
```http
POST /api/v1/login
```

**Request Body:**
```json
{
  "email": "john@example.com",
  "password": "password123"
}
```

**Response (200):** Same as Register

### 3. Refresh Token
```http
POST /api/v1/refresh
```

**Request Body:**
```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response (200):** Same as Register

---

## Users

### 1. Get Current User Profile
```http
GET /api/v1/users/me
```
**Auth Required:** Yes

**Response (200):**
```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "John Doe",
    "email": "john@example.com",
    "role": "user",
    "created_at": "2025-01-01T00:00:00Z",
    "updated_at": "2025-01-01T00:00:00Z"
  }
}
```

### 2. Update Current User Profile
```http
PATCH /api/v1/users/me
```
**Auth Required:** Yes

**Request Body:**
```json
{
  "name": "John Updated"
}
```

**Response (200):** Same as Get Profile

---

## Categories

### 1. List Categories
```http
GET /api/v1/categories?page=1&limit=10
```

**Query Parameters:**
- `page` (optional): Page number, default 1
- `limit` (optional): Items per page, default 10, max 100

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440001",
      "name": "Electronics",
      "slug": "electronics",
      "description": "Electronic devices and accessories",
      "parent_id": null,
      "parent": null,
      "created_at": "2025-01-01T00:00:00Z",
      "updated_at": "2025-01-01T00:00:00Z"
    }
  ],
  "meta": {
    "total": 10,
    "page": 1,
    "limit": 10,
    "total_pages": 1,
    "has_next_page": false,
    "has_prev_page": false
  }
}
```

### 2. Get Category by ID
```http
GET /api/v1/categories/:id
```

**Response (200):**
```json
{
  "success": true,
  "data": {
    "id": "550e8400-e29b-41d4-a716-446655440001",
    "name": "Electronics",
    "slug": "electronics",
    "description": "Electronic devices and accessories",
    "parent_id": null,
    "parent": null,
    "created_at": "2025-01-01T00:00:00Z",
    "updated_at": "2025-01-01T00:00:00Z"
  }
}
```

### 3. Create Category (Admin Only)
```http
POST /api/v1/categories
```
**Auth Required:** Yes (Admin)

**Request Body:**
```json
{
  "name": "Smartphones",
  "slug": "smartphones",
  "description": "Mobile phones and accessories",
  "parent_id": "550e8400-e29b-41d4-a716-446655440001"
}
```

**Response (201):** Same as Get Category

### 4. Update Category (Admin Only)
```http
PUT /api/v1/categories/:id
PATCH /api/v1/categories/:id
```
**Auth Required:** Yes (Admin)

**Request Body:** Same as Create (all fields optional)

### 5. Delete Category (Admin Only)
```http
DELETE /api/v1/categories/:id
```
**Auth Required:** Yes (Admin)

**Response (200):**
```json
{
  "success": true,
  "data": {
    "message": "Category deleted successfully"
  }
}
```

---

## Products

### 1. List Products
```http
GET /api/v1/products?page=1&limit=10
```

**Query Parameters:**
- `page` (optional): Page number
- `limit` (optional): Items per page

**Response (200):**
```json
{
  "success": true,
  "data": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440002",
      "name": "Laptop Pro 15",
      "slug": "laptop-pro-15",
      "description": "High-performance laptop",
      "price": "1299.99",
      "stock": 50,
      "category_id": "550e8400-e29b-41d4-a716-446655440001",
      "category": {
        "id": "550e8400-e29b-41d4-a716-446655440001",
        "name": "Electronics",
        "slug": "electronics"
      },
      "images": [
        {
          "id": "img-001",
          "product_id": "550e8400-e29b-41d4-a716-446655440002",
          "url": "https://example.com/image.jpg",
          "is_primary": true,
          "sort_order": 0,
          "created_at": "2025-01-01T00:00:00Z"
        }
      ],
      "created_at": "2025-01-01T00:00:00Z",
      "updated_at": "2025-01-01T00:00:00Z"
    }
  ],
  "meta": {
    "total": 50,
    "page": 1,
    "limit": 10,
    "total_pages": 5,
    "has_next_page": true,
    "has_prev_page": false
  }
}
```

### 2. Get Product by ID
```http
GET /api/v1/products/:id
```

**Response (200):** Single product object

### 3. Create Product (Admin Only)
```http
POST /api/v1/products
```
**Auth Required:** Yes (Admin)

**Request Body:**
```json
{
  "name": "Wireless Mouse",
  "slug": "wireless-mouse",
  "description": "Ergonomic wireless mouse",
  "price": "29.99",
  "stock": 200,
  "category_id": "550e8400-e29b-41d4-a716-446655440001"
}
```

**Validation:**
- `name`: required, min 2, max 255
- `slug`: required, min 2, max 255, unique
- `price`: required, > 0
- `stock`: required, >= 0
- `category_id`: required, must exist

**Response (201):** Product object

### 4. Update Product (Admin Only)
```http
PUT /api/v1/products/:id
PATCH /api/v1/products/:id
```
**Auth Required:** Yes (Admin)

**Request Body:** All fields optional

### 5. Delete Product (Admin Only)
```http
DELETE /api/v1/products/:id
```
**Auth Required:** Yes (Admin)

---

## Orders

### 1. Create Order
```http
POST /api/v1/orders
```
**Auth Required:** Yes

**Request Body:**
```json
{
  "items": [
    {
      "product_id": "550e8400-e29b-41d4-a716-446655440002",
      "quantity": 2
    },
    {
      "product_id": "550e8400-e29b-41d4-a716-446655440003",
      "quantity": 1
    }
  ]
}
```

**Business Logic:**
- Kiểm tra stock availability
- Atomic stock decrement
- Snapshot product price tại thời điểm đặt hàng
- Tính total_price tự động
- Sử dụng database transaction

**Response (201):**
```json
{
  "success": true,
  "data": {
    "id": "order-001",
    "user_id": "550e8400-e29b-41d4-a716-446655440000",
    "status": "pending",
    "total_price": "2629.97",
    "items": [
      {
        "id": "item-001",
        "order_id": "order-001",
        "product_id": "550e8400-e29b-41d4-a716-446655440002",
        "product": {
          "id": "550e8400-e29b-41d4-a716-446655440002",
          "name": "Laptop Pro 15",
          "price": "1299.99"
        },
        "quantity": 2,
        "price": "1299.99",
        "created_at": "2025-01-01T00:00:00Z"
      }
    ],
    "created_at": "2025-01-01T00:00:00Z",
    "updated_at": "2025-01-01T00:00:00Z"
  }
}
```

### 2. Get My Orders
```http
GET /api/v1/orders/me?page=1&limit=10
```
**Auth Required:** Yes

**Response (200):** List of user's orders with pagination

### 3. Get Order by ID
```http
GET /api/v1/orders/:id
```
**Auth Required:** Yes

**Authorization:**
- Regular users: can only view their own orders
- Admin: can view all orders

**Response (200):** Single order object

### 4. Update Order Status (Admin Only)
```http
PATCH /api/v1/orders/:id/status
```
**Auth Required:** Yes (Admin)

**Request Body:**
```json
{
  "status": "paid"
}
```

**Valid Statuses:**
- `pending`
- `paid`
- `processing`
- `shipped`
- `delivered`
- `cancelled`

**Response (200):** Updated order object

---

## Payments

### 1. Create Payment (Mock)
```http
POST /api/v1/payments/mock
```
**Auth Required:** Yes

**Request Body:**
```json
{
  "order_id": "order-001",
  "idempotency_key": "unique-key-12345",
  "payment_method": "credit_card"
}
```

**Payment Methods:**
- `credit_card`
- `debit_card`
- `paypal`
- `bank_transfer`

**Features:**
- **Idempotency**: Sử dụng `idempotency_key` để tránh double charge
- **Transaction**: Atomic update order status + create payment record
- **Mock Gateway**: Luôn trả về success (production cần integrate payment gateway)

**Response (201):**
```json
{
  "success": true,
  "data": {
    "id": "payment-001",
    "order_id": "order-001",
    "amount": "2629.97",
    "status": "completed",
    "idempotency_key": "unique-key-12345",
    "payment_method": "credit_card",
    "transaction_id": "TXN-a1b2c3d4",
    "created_at": "2025-01-01T00:00:00Z",
    "updated_at": "2025-01-01T00:00:00Z"
  }
}
```

**Idempotency:**
Nếu gọi lại với cùng `idempotency_key`, sẽ trả về payment record đã tạo trước đó.

---

## Error Responses

### Format
```json
{
  "success": false,
  "error_code": "ERROR_CODE",
  "message": "Human readable error message",
  "details": null
}
```

### Common Error Codes

| Code | HTTP Status | Description |
|------|-------------|-------------|
| `VALIDATION_ERROR` | 400 | Request validation failed |
| `BAD_REQUEST` | 400 | Invalid request |
| `UNAUTHORIZED` | 401 | Missing or invalid token |
| `FORBIDDEN` | 403 | Insufficient permissions |
| `NOT_FOUND` | 404 | Resource not found |
| `USER_ALREADY_EXISTS` | 409 | Email already registered |
| `PRODUCT_ALREADY_EXISTS` | 409 | Product slug already exists |
| `INSUFFICIENT_STOCK` | 400 | Not enough stock |
| `INVALID_CREDENTIALS` | 401 | Wrong email/password |
| `INTERNAL_ERROR` | 500 | Server error |

### Validation Error Example
```json
{
  "success": false,
  "error_code": "VALIDATION_ERROR",
  "message": "Validation failed",
  "details": {
    "email": "email must be a valid email address",
    "password": "password must be at least 6 characters"
  }
}
```

---

## Testing with cURL

### Register & Login
```bash
# Register
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test User",
    "email": "test@example.com",
    "password": "password123"
  }'

# Login
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

### Authenticated Request
```bash
# Get profile
curl http://localhost:8080/api/v1/users/me \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN"
```

### Create Order
```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -d '{
    "items": [
      {"product_id": "PRODUCT_ID", "quantity": 2}
    ]
  }'
```

---

## Rate Limiting
⚠️ **TODO**: Chưa implement rate limiting. Nên thêm middleware rate limit cho production.

## API Versioning
API được version qua URL path (`/api/v1/`). Future versions sẽ là `/api/v2/`, etc.

## Pagination
Tất cả list endpoints support pagination:
- Default: `page=1`, `limit=10`
- Max limit: 100 items per page
- Response bao gồm `meta` object với thông tin pagination

## Preloading & N+1 Prevention
- Product list: auto preload `Category`, `Images`
- Order list: auto preload `Items`, `Items.Product`
- Category list: auto preload `Parent`

Tránh N+1 query problem bằng cách sử dụng GORM Preload.
