# Quick Start Guide

Get your eCommerce backend up and running in 5 minutes!

## Prerequisites

- Go 1.21+
- MySQL 8.0+
- Make (optional)

## Quick Setup

### 1. Environment Setup

```bash
# Copy environment file
cp .env.example .env

# Edit .env with your database credentials
# Minimum required:
# DB_HOST=localhost
# DB_USER=root
# DB_PASSWORD=yourpassword
# DB_NAME=ecommerce
```

### 2. Database Setup

**Option A: Using Docker**
```bash
make docker-db
```

**Option B: Using local MySQL**
```bash
# Create database manually
mysql -u root -p
> CREATE DATABASE ecommerce;
> EXIT;
```

### 3. Install Dependencies

```bash
go mod download
```

### 4. Run the Application

The application will auto-migrate the database on startup.

```bash
# Run with sample data
make seed
make run

# Or with hot reload (requires air)
make watch
```

The server will start on `http://localhost:8080`

## Quick Test

### 1. Register a User
```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test User",
    "email": "test@example.com",
    "password": "password123"
  }'
```

Response:
```json
{
  "success": true,
  "data": {
    "access_token": "eyJhbGc...",
    "refresh_token": "eyJhbGc...",
    "token_type": "Bearer",
    "expires_in": 900,
    "user": {
      "id": "uuid",
      "name": "Test User",
      "email": "test@example.com",
      "role": "user"
    }
  }
}
```

### 2. Login
```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "password123"
  }'
```

### 3. Get Products
```bash
curl http://localhost:8080/api/v1/products
```

### 4. Create an Order

```bash
# First, get a product ID from the products list
# Then use it to create an order

curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_ACCESS_TOKEN" \
  -d '{
    "items": [
      {
        "product_id": "PRODUCT_ID_FROM_LIST",
        "quantity": 2
      }
    ]
  }'
```

## Health Checks

```bash
# Health check
curl http://localhost:8080/healthz

# Readiness check
curl http://localhost:8080/readyz

# Metrics
curl http://localhost:8080/metrics
```

## Seed Data

After running `make seed`, you can use these test accounts:

**Admin Account:**
- Email: `admin@example.com`
- Password: `admin123`

**User Account:**
- Email: `john@example.com`
- Password: `password123`

## Development Commands

```bash
# Run tests
make test

# Run with hot reload
make watch

# Lint code
make lint

# Format code
make fmt

# Build binary
make build
```

## Troubleshooting

### Database Connection Error

Make sure MySQL is running and credentials in `.env` are correct:
```bash
mysql -u root -p
> SHOW DATABASES;
```

### Port Already in Use

Change the port in `.env`:
```
PORT=8081
```

### Dependencies Issues

```bash
go mod tidy
go mod download
```

## Next Steps

- Read the full [README.md](README.md) for detailed documentation
- Check [openapi.yaml](openapi.yaml) for complete API reference
- Explore the codebase structure in the README
- Run integration tests: `make test-integration`

## API Endpoints Summary

| Method | Endpoint | Description | Auth Required |
|--------|----------|-------------|---------------|
| POST | `/api/v1/register` | Register new user | No |
| POST | `/api/v1/login` | Login user | No |
| POST | `/api/v1/refresh` | Refresh token | No |
| GET | `/api/v1/products` | List products | No |
| GET | `/api/v1/products/:id` | Get product | No |
| POST | `/api/v1/products` | Create product | Admin |
| PUT | `/api/v1/products/:id` | Update product | Admin |
| DELETE | `/api/v1/products/:id` | Delete product | Admin |
| GET | `/api/v1/users/me` | Get profile | Yes |
| PATCH | `/api/v1/users/me` | Update profile | Yes |
| POST | `/api/v1/orders` | Create order | Yes |
| GET | `/api/v1/orders/me` | Get my orders | Yes |
| GET | `/api/v1/orders/:id` | Get order | Yes |
| PATCH | `/api/v1/orders/:id/status` | Update order status | Admin |
| POST | `/api/v1/payments/mock` | Create payment | Yes |

## Support

For issues and questions, open an issue on GitHub or check the documentation.
