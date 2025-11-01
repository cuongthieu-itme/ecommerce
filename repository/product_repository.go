package repository

import (
	"github.com/ecommerce/backend/domain"
	"gorm.io/gorm"
)

// ProductRepository defines the interface for product data operations
type ProductRepository interface {
	Create(product *domain.Product) error
	FindByID(id string, preload ...string) (*domain.Product, error)
	FindBySlug(slug string, preload ...string) (*domain.Product, error)
	Update(product *domain.Product) error
	Delete(id string) error
	List(offset, limit int, preload ...string) ([]domain.Product, int64, error)
	FindByCategoryID(categoryID string, offset, limit int, preload ...string) ([]domain.Product, int64, error)
	DecrementStock(productID string, quantity int) error
	IncrementStock(productID string, quantity int) error
}

// productRepository implements ProductRepository
type productRepository struct {
	db *gorm.DB
}

// NewProductRepository creates a new product repository
func NewProductRepository(db *gorm.DB) ProductRepository {
	return &productRepository{db: db}
}

// Create creates a new product
func (r *productRepository) Create(product *domain.Product) error {
	return r.db.Create(product).Error
}

// FindByID finds a product by ID with optional preloading
func (r *productRepository) FindByID(id string, preload ...string) (*domain.Product, error) {
	var product domain.Product
	query := r.db

	// Apply preloads to avoid N+1
	for _, p := range preload {
		query = query.Preload(p)
	}

	err := query.Where("id = ?", id).First(&product).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}
	return &product, nil
}

// FindBySlug finds a product by slug with optional preloading
func (r *productRepository) FindBySlug(slug string, preload ...string) (*domain.Product, error) {
	var product domain.Product
	query := r.db

	// Apply preloads to avoid N+1
	for _, p := range preload {
		query = query.Preload(p)
	}

	err := query.Where("slug = ?", slug).First(&product).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrProductNotFound
		}
		return nil, err
	}
	return &product, nil
}

// Update updates a product
func (r *productRepository) Update(product *domain.Product) error {
	return r.db.Save(product).Error
}

// Delete deletes a product
func (r *productRepository) Delete(id string) error {
	return r.db.Delete(&domain.Product{}, "id = ?", id).Error
}

// List returns a list of products with pagination and optional preloading
func (r *productRepository) List(offset, limit int, preload ...string) ([]domain.Product, int64, error) {
	var products []domain.Product
	var total int64

	// Count total
	if err := r.db.Model(&domain.Product{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Build query with preloads
	query := r.db
	for _, p := range preload {
		query = query.Preload(p)
	}

	// Get paginated results
	err := query.Offset(offset).Limit(limit).Find(&products).Error
	return products, total, err
}

// FindByCategoryID returns products by category ID with pagination
func (r *productRepository) FindByCategoryID(categoryID string, offset, limit int, preload ...string) ([]domain.Product, int64, error) {
	var products []domain.Product
	var total int64

	// Count total
	if err := r.db.Model(&domain.Product{}).Where("category_id = ?", categoryID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Build query with preloads
	query := r.db.Where("category_id = ?", categoryID)
	for _, p := range preload {
		query = query.Preload(p)
	}

	// Get paginated results
	err := query.Offset(offset).Limit(limit).Find(&products).Error
	return products, total, err
}

// DecrementStock decrements product stock atomically
func (r *productRepository) DecrementStock(productID string, quantity int) error {
	result := r.db.Model(&domain.Product{}).
		Where("id = ? AND stock >= ?", productID, quantity).
		Update("stock", gorm.Expr("stock - ?", quantity))

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return domain.ErrInsufficientStock
	}

	return nil
}

// IncrementStock increments product stock atomically
func (r *productRepository) IncrementStock(productID string, quantity int) error {
	return r.db.Model(&domain.Product{}).
		Where("id = ?", productID).
		Update("stock", gorm.Expr("stock + ?", quantity)).Error
}
