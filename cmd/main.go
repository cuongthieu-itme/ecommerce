package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/ecommerce/backend/config"
	httpDelivery "github.com/ecommerce/backend/delivery/http"
	"github.com/ecommerce/backend/delivery/http/handlers"
	"github.com/ecommerce/backend/repository"
	"github.com/ecommerce/backend/usecase"
	"github.com/ecommerce/backend/utils"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize logger
	logger, err := config.InitLogger(cfg.Logger.Level)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	logger.Info("Starting eCommerce backend server",
		zap.String("env", cfg.Env),
		zap.String("port", cfg.Server.Port),
	)

	// Initialize database
	db, err := config.InitDatabase(&cfg.Database, cfg.Logger.Level)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}

	// Run migrations
	if err := config.AutoMigrate(db); err != nil {
		logger.Fatal("Failed to run migrations", zap.Error(err))
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	productRepo := repository.NewProductRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	orderRepo := repository.NewOrderRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)

	// Initialize JWT manager
	jwtManager := utils.NewJWTManager(
		cfg.JWT.SecretKey,
		cfg.JWT.AccessTokenDuration,
		cfg.JWT.RefreshTokenDuration,
	)

	// Initialize validator
	validator := utils.NewValidator()

	// Initialize use cases
	authUsecase := usecase.NewAuthUsecase(userRepo, jwtManager)
	userUsecase := usecase.NewUserUsecase(userRepo)
	categoryUsecase := usecase.NewCategoryUsecase(categoryRepo)
	productUsecase := usecase.NewProductUsecase(productRepo, categoryRepo)
	orderUsecase := usecase.NewOrderUsecase(db, orderRepo, productRepo)
	paymentUsecase := usecase.NewPaymentUsecase(db, paymentRepo, orderRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authUsecase, validator)
	userHandler := handlers.NewUserHandler(userUsecase, validator)
	categoryHandler := handlers.NewCategoryHandler(categoryUsecase, validator)
	productHandler := handlers.NewProductHandler(productUsecase, validator)
	orderHandler := handlers.NewOrderHandler(orderUsecase, validator)
	paymentHandler := handlers.NewPaymentHandler(paymentUsecase, validator)
	healthHandler := handlers.NewHealthHandler(db)

	// Setup router
	router := httpDelivery.SetupRouter(&httpDelivery.RouterConfig{
		AuthHandler:     authHandler,
		UserHandler:     userHandler,
		CategoryHandler: categoryHandler,
		ProductHandler:  productHandler,
		OrderHandler:    orderHandler,
		PaymentHandler:  paymentHandler,
		HealthHandler:   healthHandler,
		JWTManager:      jwtManager,
		Logger:          logger,
	})

	// Create HTTP server
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// Start server in a goroutine
	go func() {
		logger.Info("Server listening", zap.String("address", srv.Addr))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Create shutdown context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	// Attempt graceful shutdown
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	// Close database connection
	if err := config.CloseDatabase(db); err != nil {
		logger.Error("Failed to close database connection", zap.Error(err))
	}

	logger.Info("Server stopped gracefully")
}
