package main

import (
	"log"

	"github.com/ecommerce/backend/config"
	"github.com/ecommerce/backend/domain"
	"github.com/shopspring/decimal"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize database
	db, err := config.InitDatabase(&cfg.Database, cfg.Logger.Level)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	log.Println("Starting database seeding...")

	// Create admin user
	adminUser := &domain.User{
		Name:  "Admin User",
		Email: "admin@example.com",
		Role:  domain.RoleAdmin,
	}
	if err := adminUser.HashPassword("admin123"); err != nil {
		log.Fatalf("Failed to hash admin password: %v", err)
	}
	if err := db.Create(adminUser).Error; err != nil {
		log.Printf("Admin user might already exist: %v", err)
	} else {
		log.Println("✓ Admin user created")
	}

	// Create regular user
	regularUser := &domain.User{
		Name:  "John Doe",
		Email: "john@example.com",
		Role:  domain.RoleUser,
	}
	if err := regularUser.HashPassword("password123"); err != nil {
		log.Fatalf("Failed to hash user password: %v", err)
	}
	if err := db.Create(regularUser).Error; err != nil {
		log.Printf("Regular user might already exist: %v", err)
	} else {
		log.Println("✓ Regular user created")
	}

	// Create categories
	categories := []domain.Category{
		{Name: "Electronics", Slug: "electronics", Description: "Electronic devices and accessories"},
		{Name: "Clothing", Slug: "clothing", Description: "Apparel and fashion items"},
		{Name: "Books", Slug: "books", Description: "Physical and digital books"},
		{Name: "Home & Garden", Slug: "home-garden", Description: "Home and garden products"},
	}

	for _, category := range categories {
		if err := db.Create(&category).Error; err != nil {
			log.Printf("Category %s might already exist: %v", category.Name, err)
		} else {
			log.Printf("✓ Category created: %s", category.Name)
		}
	}

	// Get first category for products
	var electronicsCategory domain.Category
	db.Where("slug = ?", "electronics").First(&electronicsCategory)

	// Create products
	products := []domain.Product{
		{
			Name:        "Laptop Pro 15",
			Slug:        "laptop-pro-15",
			Description: "High-performance laptop for professionals",
			Price:       decimal.NewFromFloat(1299.99),
			Stock:       50,
			CategoryID:  electronicsCategory.ID,
		},
		{
			Name:        "Wireless Mouse",
			Slug:        "wireless-mouse",
			Description: "Ergonomic wireless mouse with long battery life",
			Price:       decimal.NewFromFloat(29.99),
			Stock:       200,
			CategoryID:  electronicsCategory.ID,
		},
		{
			Name:        "USB-C Cable",
			Slug:        "usb-c-cable",
			Description: "Fast charging USB-C cable, 2 meters",
			Price:       decimal.NewFromFloat(12.99),
			Stock:       500,
			CategoryID:  electronicsCategory.ID,
		},
		{
			Name:        "Noise Cancelling Headphones",
			Slug:        "noise-cancelling-headphones",
			Description: "Premium over-ear headphones with active noise cancellation",
			Price:       decimal.NewFromFloat(299.99),
			Stock:       100,
			CategoryID:  electronicsCategory.ID,
		},
	}

	for _, product := range products {
		if err := db.Create(&product).Error; err != nil {
			log.Printf("Product %s might already exist: %v", product.Name, err)
		} else {
			log.Printf("✓ Product created: %s", product.Name)
		}
	}

	log.Println("Database seeding completed!")
	log.Println("\nTest credentials:")
	log.Println("Admin: admin@example.com / admin123")
	log.Println("User: john@example.com / password123")
}
