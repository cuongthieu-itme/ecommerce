package repository

import (
	"github.com/ecommerce/backend/domain"
	"gorm.io/gorm"
)

// OrderRepository defines the interface for order data operations
type OrderRepository interface {
	Create(order *domain.Order) error
	FindByID(id string, preload ...string) (*domain.Order, error)
	Update(order *domain.Order) error
	Delete(id string) error
	List(offset, limit int, preload ...string) ([]domain.Order, int64, error)
	FindByUserID(userID string, offset, limit int, preload ...string) ([]domain.Order, int64, error)
	UpdateStatus(id, status string) error
}

// orderRepository implements OrderRepository
type orderRepository struct {
	db *gorm.DB
}

// NewOrderRepository creates a new order repository
func NewOrderRepository(db *gorm.DB) OrderRepository {
	return &orderRepository{db: db}
}

// Create creates a new order
func (r *orderRepository) Create(order *domain.Order) error {
	return r.db.Create(order).Error
}

// FindByID finds an order by ID with optional preloading
func (r *orderRepository) FindByID(id string, preload ...string) (*domain.Order, error) {
	var order domain.Order
	query := r.db

	// Apply preloads to avoid N+1
	for _, p := range preload {
		query = query.Preload(p)
	}

	err := query.Where("id = ?", id).First(&order).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrOrderNotFound
		}
		return nil, err
	}
	return &order, nil
}

// Update updates an order
func (r *orderRepository) Update(order *domain.Order) error {
	return r.db.Save(order).Error
}

// Delete deletes an order
func (r *orderRepository) Delete(id string) error {
	return r.db.Delete(&domain.Order{}, "id = ?", id).Error
}

// List returns a list of orders with pagination
func (r *orderRepository) List(offset, limit int, preload ...string) ([]domain.Order, int64, error) {
	var orders []domain.Order
	var total int64

	// Count total
	if err := r.db.Model(&domain.Order{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Build query with preloads
	query := r.db
	for _, p := range preload {
		query = query.Preload(p)
	}

	// Get paginated results
	err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&orders).Error
	return orders, total, err
}

// FindByUserID returns orders by user ID with pagination
func (r *orderRepository) FindByUserID(userID string, offset, limit int, preload ...string) ([]domain.Order, int64, error) {
	var orders []domain.Order
	var total int64

	// Count total
	if err := r.db.Model(&domain.Order{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Build query with preloads
	query := r.db.Where("user_id = ?", userID)
	for _, p := range preload {
		query = query.Preload(p)
	}

	// Get paginated results
	err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&orders).Error
	return orders, total, err
}

// UpdateStatus updates order status
func (r *orderRepository) UpdateStatus(id, status string) error {
	return r.db.Model(&domain.Order{}).Where("id = ?", id).Update("status", status).Error
}
