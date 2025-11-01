package http

import (
	"github.com/ecommerce/backend/delivery/http/handlers"
	"github.com/ecommerce/backend/delivery/middleware"
	"github.com/ecommerce/backend/utils"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
)

// RouterConfig holds dependencies for router setup
type RouterConfig struct {
	AuthHandler     *handlers.AuthHandler
	UserHandler     *handlers.UserHandler
	ProductHandler  *handlers.ProductHandler
	CategoryHandler *handlers.CategoryHandler
	OrderHandler    *handlers.OrderHandler
	PaymentHandler  *handlers.PaymentHandler
	HealthHandler   *handlers.HealthHandler
	JWTManager      *utils.JWTManager
	Logger          *zap.Logger
}

// SetupRouter sets up the HTTP router with all routes
func SetupRouter(cfg *RouterConfig) *gin.Engine {
	// Set Gin mode
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()

	// Global middleware
	r.Use(gin.Recovery())
	r.Use(middleware.CORS())
	r.Use(middleware.LoggerMiddleware(cfg.Logger))
	r.Use(middleware.ErrorHandler(cfg.Logger))

	// Health checks
	r.GET("/healthz", cfg.HealthHandler.Health)
	r.GET("/readyz", cfg.HealthHandler.Ready)

	// Metrics endpoint for Prometheus
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// API v1 routes
	v1 := r.Group("/api/v1")
	{
		// Public routes - Authentication
		v1.POST("/register", cfg.AuthHandler.Register)
		v1.POST("/login", cfg.AuthHandler.Login)
		v1.POST("/refresh", cfg.AuthHandler.RefreshToken)

		// Public routes - Products (read-only)
		v1.GET("/products", cfg.ProductHandler.List)
		v1.GET("/products/:id", cfg.ProductHandler.GetByID)

		// Public routes - Categories (read-only)
		v1.GET("/categories", cfg.CategoryHandler.List)
		v1.GET("/categories/:id", cfg.CategoryHandler.GetByID)

		// Protected routes - require authentication
		auth := v1.Group("")
		auth.Use(middleware.AuthMiddleware(cfg.JWTManager))
		{
			// User routes
			auth.GET("/users/me", cfg.UserHandler.GetMe)
			auth.PATCH("/users/me", cfg.UserHandler.UpdateMe)

			// Order routes
			auth.POST("/orders", cfg.OrderHandler.Create)
			auth.GET("/orders/me", cfg.OrderHandler.GetMyOrders)
			auth.GET("/orders/:id", cfg.OrderHandler.GetByID)

			// Payment routes
			auth.POST("/payments/mock", cfg.PaymentHandler.CreatePayment)
		}

		// Admin routes - require authentication and admin role
		admin := v1.Group("")
		admin.Use(middleware.AuthMiddleware(cfg.JWTManager))
		admin.Use(middleware.AdminMiddleware())
		{
			// Category management
			admin.POST("/categories", cfg.CategoryHandler.Create)
			admin.PUT("/categories/:id", cfg.CategoryHandler.Update)
			admin.PATCH("/categories/:id", cfg.CategoryHandler.Update)
			admin.DELETE("/categories/:id", cfg.CategoryHandler.Delete)

			// Product management
			admin.POST("/products", cfg.ProductHandler.Create)
			admin.PUT("/products/:id", cfg.ProductHandler.Update)
			admin.PATCH("/products/:id", cfg.ProductHandler.Update)
			admin.DELETE("/products/:id", cfg.ProductHandler.Delete)

			// Order management
			admin.PATCH("/orders/:id/status", cfg.OrderHandler.UpdateStatus)
		}
	}

	return r
}
