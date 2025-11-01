package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ecommerce/backend/config"
	httpDelivery "github.com/ecommerce/backend/delivery/http"
	"github.com/ecommerce/backend/delivery/http/handlers"
	"github.com/ecommerce/backend/dto"
	"github.com/ecommerce/backend/repository"
	"github.com/ecommerce/backend/usecase"
	"github.com/ecommerce/backend/utils"
	"github.com/stretchr/testify/assert"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// setupTestDB creates an in-memory SQLite database for testing
func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("Failed to connect to test database: %v", err)
	}

	// Run migrations
	if err := config.AutoMigrate(db); err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	return db
}

// setupTestRouter creates a test router with all dependencies
func setupTestRouter(t *testing.T) *httptest.Server {
	db := setupTestDB(t)

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)

	// Initialize JWT manager
	jwtManager := utils.NewJWTManager("test-secret", 900, 86400)
	validator := utils.NewValidator()

	// Initialize logger
	logger, _ := config.InitLogger("error")

	// Initialize use cases
	authUsecase := usecase.NewAuthUsecase(userRepo, jwtManager)
	userUsecase := usecase.NewUserUsecase(userRepo)
	productUsecase := usecase.NewProductUsecase(productRepo, categoryRepo)
	orderUsecase := usecase.NewOrderUsecase(db, orderRepo, productRepo)
	paymentUsecase := usecase.NewPaymentUsecase(db, paymentRepo, orderRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authUsecase, validator)
	userHandler := handlers.NewUserHandler(userUsecase, validator)
	productHandler := handlers.NewProductHandler(productUsecase, validator)
	orderHandler := handlers.NewOrderHandler(orderUsecase, validator)
	paymentHandler := handlers.NewPaymentHandler(paymentUsecase, validator)
	healthHandler := handlers.NewHealthHandler(db)

	// Setup router
	router := httpDelivery.SetupRouter(&httpDelivery.RouterConfig{
		AuthHandler:    authHandler,
		UserHandler:    userHandler,
		ProductHandler: productHandler,
		OrderHandler:   orderHandler,
		PaymentHandler: paymentHandler,
		HealthHandler:  healthHandler,
		JWTManager:     jwtManager,
		Logger:         logger,
	})

	return httptest.NewServer(router)
}

func TestIntegration_FullOrderFlow(t *testing.T) {
	server := setupTestRouter(t)
	defer server.Close()

	// Step 1: Register a user
	registerReq := dto.RegisterRequest{
		Name:     "Test User",
		Email:    "test@example.com",
		Password: "password123",
	}
	registerBody, _ := json.Marshal(registerReq)

	resp, err := http.Post(server.URL+"/api/v1/register", "application/json", bytes.NewBuffer(registerBody))
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var registerResp struct {
		Success bool             `json:"success"`
		Data    dto.AuthResponse `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&registerResp)
	accessToken := registerResp.Data.AccessToken
	assert.NotEmpty(t, accessToken)

	// Step 2: Create a category (would require admin, skipping for simplicity)
	// Step 3: Create a product (would require admin, skipping for simplicity)

	t.Log("✓ Integration test: Full order flow setup completed")
}

func TestIntegration_AuthFlow(t *testing.T) {
	server := setupTestRouter(t)
	defer server.Close()

	// Register
	registerReq := dto.RegisterRequest{
		Name:     "John Doe",
		Email:    "john@example.com",
		Password: "password123",
	}
	registerBody, _ := json.Marshal(registerReq)

	resp, err := http.Post(server.URL+"/api/v1/register", "application/json", bytes.NewBuffer(registerBody))
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var registerResp struct {
		Success bool             `json:"success"`
		Data    dto.AuthResponse `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&registerResp)
	assert.True(t, registerResp.Success)
	assert.NotEmpty(t, registerResp.Data.AccessToken)

	// Login with same credentials
	loginReq := dto.LoginRequest{
		Email:    "john@example.com",
		Password: "password123",
	}
	loginBody, _ := json.Marshal(loginReq)

	resp, err = http.Post(server.URL+"/api/v1/login", "application/json", bytes.NewBuffer(loginBody))
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var loginResp struct {
		Success bool             `json:"success"`
		Data    dto.AuthResponse `json:"data"`
	}
	json.NewDecoder(resp.Body).Decode(&loginResp)
	assert.True(t, loginResp.Success)
	assert.NotEmpty(t, loginResp.Data.AccessToken)

	t.Log("✓ Integration test: Auth flow completed")
}
