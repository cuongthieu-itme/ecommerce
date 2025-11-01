# eCommerce Backend - Production-Ready Clean Architecture

A production-ready eCommerce backend API built with Go, following Clean Architecture principles. This project demonstrates best practices for building scalable, maintainable, and testable Go applications.

## Features

- **Clean Architecture**: Separation of concerns with domain, usecase, repository, and delivery layers
- **JWT Authentication**: Secure authentication with access and refresh tokens
- **Database**: MySQL with GORM ORM
- **Migrations**: Database migration support
- **Validation**: Request validation with go-playground/validator
- **Structured Logging**: JSON logging with zap
- **Graceful Shutdown**: Proper handling of SIGINT/SIGTERM signals
- **Health Checks**: `/healthz` and `/readyz` endpoints
- **Metrics**: Prometheus metrics endpoint
- **Hot Reload**: Development mode with Air
- **Testing**: Unit tests and integration tests
- **CI/CD**: GitHub Actions workflow
- **API Documentation**: OpenAPI 3.0 specification
- **Lowercase JSON**: All JSON responses use snake_case
- **N+1 Prevention**: Optimized database queries with preloading
- **Transactions**: ACID-compliant order processing
- **Idempotency**: Payment idempotency key support
- **Decimal Precision**: shopspring/decimal for money fields

## Tech Stack

- **Language**: Go 1.21+
- **Web Framework**: Gin
- **ORM**: GORM
- **Database**: MySQL 8.0
- **Authentication**: JWT (golang-jwt/jwt)
- **Validation**: go-playground/validator
- **Logging**: uber-go/zap
- **Hot Reload**: air-verse/air
- **Testing**: testify
- **Linting**: golangci-lint
- **Migrations**: golang-migrate/migrate

## Project Structure

```
ecommerce/
├── cmd/
│   └── main.go                 # Application entry point
├── config/
│   ├── config.go               # Configuration loader
│   ├── database.go             # Database setup
│   └── logger.go               # Logger setup
├── domain/                     # Domain entities and errors
│   ├── user.go
│   ├── product.go
│   ├── category.go
│   ├── order.go
│   ├── payment.go
│   └── errors.go
├── dto/                        # Data Transfer Objects
│   ├── auth.go
│   ├── user.go
│   ├── product.go
│   ├── order.go
│   └── payment.go
├── repository/                 # Data access layer
│   ├── user_repository.go
│   ├── product_repository.go
│   ├── category_repository.go
│   ├── order_repository.go
│   └── payment_repository.go
├── usecase/                    # Business logic
│   ├── auth_usecase.go
│   ├── user_usecase.go
│   ├── product_usecase.go
│   ├── order_usecase.go
│   └── payment_usecase.go
├── delivery/
│   ├── http/
│   │   ├── handlers/          # HTTP handlers
│   │   └── router.go          # Router setup
│   └── middleware/            # Middleware
│       ├── auth.go
│       ├── cors.go
│       ├── error.go
│       └── logger.go
├── utils/                      # Utility functions
│   ├── error.go
│   ├── response.go
│   ├── pagination.go
│   ├── validator.go
│   └── jwt.go
├── migrations/                 # Database migrations
├── scripts/                    # Utility scripts
│   └── seed.go
├── test/                       # Integration tests
├── .air.toml                   # Air configuration
├── .env.example                # Environment variables example
├── Makefile                    # Build automation
├── openapi.yaml                # API documentation
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.21 or higher
- MySQL 8.0 or higher
- Make (optional, for using Makefile commands)

### Installation

1. **Clone the repository**
   ```bash
   cd ecommerce
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Set up environment variables**
   ```bash
   cp .env.example .env
   ```

   Edit `.env` with your database credentials and other settings.

4. **Start MySQL** (using Docker)
   ```bash
   make docker-db
   ```

   Or use your local MySQL instance.

5. **Run migrations** (optional, AutoMigrate runs on startup)
   ```bash
   make migrate-up
   ```

6. **Seed the database**
   ```bash
   make seed
   ```

7. **Run the application**
   ```bash
   make run
   ```

   Or with hot reload:
   ```bash
   make watch
   ```

The server will start on `http://localhost:8080`

## Configuration

Configuration is managed through environment variables. See `.env.example` for all available options:

| Variable | Description | Default |
|----------|-------------|---------|
| `APP_ENV` | Environment (development/test/production) | development |
| `PORT` | Server port | 8080 |
| `DB_HOST` | Database host | localhost |
| `DB_PORT` | Database port | 3306 |
| `DB_USER` | Database user | root |
| `DB_PASSWORD` | Database password | - |
| `DB_NAME` | Database name | ecommerce |
| `JWT_SECRET` | JWT secret key | your-secret-key |
| `JWT_ACCESS_TOKEN_DURATION` | Access token expiry | 15m |
| `JWT_REFRESH_TOKEN_DURATION` | Refresh token expiry | 168h |
| `LOG_LEVEL` | Log level (debug/info/warn/error) | info |

## API Endpoints

### Authentication
- `POST /api/v1/register` - Register a new user
- `POST /api/v1/login` - Login user
- `POST /api/v1/refresh` - Refresh access token

### Users
- `GET /api/v1/users/me` - Get current user profile
- `PATCH /api/v1/users/me` - Update current user

### Products
- `GET /api/v1/products` - List products (with pagination)
- `GET /api/v1/products/:id` - Get product by ID
- `POST /api/v1/products` - Create product (Admin only)
- `PUT /api/v1/products/:id` - Update product (Admin only)
- `DELETE /api/v1/products/:id` - Delete product (Admin only)

### Orders
- `POST /api/v1/orders` - Create order
- `GET /api/v1/orders/me` - Get user's orders
- `GET /api/v1/orders/:id` - Get order by ID
- `PATCH /api/v1/orders/:id/status` - Update order status (Admin only)

### Payments
- `POST /api/v1/payments/mock` - Create mock payment (with idempotency)

### Health
- `GET /healthz` - Health check
- `GET /readyz` - Readiness check
- `GET /metrics` - Prometheus metrics

See [openapi.yaml](openapi.yaml) for complete API documentation.

## Testing

### Run Unit Tests
```bash
make test
```

### Run Tests with Coverage
```bash
make test-coverage
```

### Run Integration Tests
```bash
make test-integration
```

### Run Linter
```bash
make lint
```

## Development

### Hot Reload
```bash
make watch
```

### Database Operations

**Run migrations**
```bash
make migrate-up
```

**Rollback migrations**
```bash
make migrate-down
```

**Seed database**
```bash
make seed
```

**Reset database** (down, up, seed)
```bash
make db-reset
```

### Build

**Build binary**
```bash
make build
```

**Clean build artifacts**
```bash
make clean
```

## Makefile Commands

Run `make help` to see all available commands:

```
Available commands:
  install-tools        Install required development tools
  run                  Run the application
  watch                Run the application with hot reload
  build                Build the application
  clean                Clean build artifacts
  test                 Run unit tests
  test-coverage        Run tests with coverage report
  test-integration     Run integration tests
  lint                 Run linter
  fmt                  Format code
  vet                  Run go vet
  tidy                 Tidy go modules
  migrate-up           Run database migrations up
  migrate-down         Run database migrations down
  migrate-create       Create a new migration
  seed                 Seed the database
  db-reset             Reset database (down, up, seed)
  docker-db            Start MySQL in Docker
  docker-db-stop       Stop MySQL Docker container
  all                  Run all checks and build
```

## Test Credentials

After seeding, you can use these credentials:

**Admin User:**
- Email: `admin@example.com`
- Password: `admin123`

**Regular User:**
- Email: `john@example.com`
- Password: `password123`

## Example API Usage

### Register
```bash
curl -X POST http://localhost:8080/api/v1/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/v1/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

### Get Products
```bash
curl http://localhost:8080/api/v1/products?page=1&limit=10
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

## Production Deployment

### Build for Production
```bash
CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o bin/ecommerce-backend ./cmd/main.go
```

### Environment Variables
Ensure all production environment variables are set:
- Set strong `JWT_SECRET`
- Configure production database
- Set `APP_ENV=production`
- Adjust timeouts and connection pools

### Security Checklist
- [ ] Use strong JWT secret
- [ ] Enable HTTPS/TLS
- [ ] Set appropriate CORS policies
- [ ] Use database connection pooling
- [ ] Enable rate limiting (TODO: implement)
- [ ] Monitor logs and metrics
- [ ] Regular security updates
- [ ] Backup database regularly

## Architecture Decisions

### Clean Architecture
The project follows Clean Architecture principles:
- **Domain Layer**: Business entities and domain errors
- **Repository Layer**: Data access abstractions
- **Usecase Layer**: Business logic and orchestration
- **Delivery Layer**: HTTP handlers and middleware

### Key Patterns
- **Repository Pattern**: Abstraction over data access
- **Dependency Injection**: Dependencies injected via constructors
- **Error Handling**: Domain errors mapped to HTTP responses
- **DTO Pattern**: Separate request/response models from domain entities

### N+1 Prevention
All list endpoints use GORM's `Preload` to avoid N+1 queries:
```go
products, _, _ := productRepo.List(offset, limit, "Category", "Images")
```

### Transactions
Critical operations use database transactions:
```go
db.Transaction(func(tx *gorm.DB) error {
    // Multiple operations in a single transaction
})
```

## License

This project is licensed under the MIT License.

## Contributing

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Support

For issues and questions, please open an issue on GitHub.
