package repository

import (
	"github.com/ecommerce/backend/domain"
	"gorm.io/gorm"
)

// PaymentRepository defines the interface for payment data operations
type PaymentRepository interface {
	Create(payment *domain.Payment) error
	FindByID(id string, preload ...string) (*domain.Payment, error)
	FindByOrderID(orderID string, preload ...string) (*domain.Payment, error)
	FindByIdempotencyKey(key string) (*domain.Payment, error)
	Update(payment *domain.Payment) error
	List(offset, limit int, preload ...string) ([]domain.Payment, int64, error)
}

// paymentRepository implements PaymentRepository
type paymentRepository struct {
	db *gorm.DB
}

// NewPaymentRepository creates a new payment repository
func NewPaymentRepository(db *gorm.DB) PaymentRepository {
	return &paymentRepository{db: db}
}

// Create creates a new payment
func (r *paymentRepository) Create(payment *domain.Payment) error {
	return r.db.Create(payment).Error
}

// FindByID finds a payment by ID with optional preloading
func (r *paymentRepository) FindByID(id string, preload ...string) (*domain.Payment, error) {
	var payment domain.Payment
	query := r.db

	// Apply preloads
	for _, p := range preload {
		query = query.Preload(p)
	}

	err := query.Where("id = ?", id).First(&payment).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrPaymentNotFound
		}
		return nil, err
	}
	return &payment, nil
}

// FindByOrderID finds a payment by order ID
func (r *paymentRepository) FindByOrderID(orderID string, preload ...string) (*domain.Payment, error) {
	var payment domain.Payment
	query := r.db

	// Apply preloads
	for _, p := range preload {
		query = query.Preload(p)
	}

	err := query.Where("order_id = ?", orderID).First(&payment).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrPaymentNotFound
		}
		return nil, err
	}
	return &payment, nil
}

// FindByIdempotencyKey finds a payment by idempotency key
func (r *paymentRepository) FindByIdempotencyKey(key string) (*domain.Payment, error) {
	var payment domain.Payment
	err := r.db.Where("idempotency_key = ?", key).First(&payment).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, domain.ErrPaymentNotFound
		}
		return nil, err
	}
	return &payment, nil
}

// Update updates a payment
func (r *paymentRepository) Update(payment *domain.Payment) error {
	return r.db.Save(payment).Error
}

// List returns a list of payments with pagination
func (r *paymentRepository) List(offset, limit int, preload ...string) ([]domain.Payment, int64, error) {
	var payments []domain.Payment
	var total int64

	// Count total
	if err := r.db.Model(&domain.Payment{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Build query with preloads
	query := r.db
	for _, p := range preload {
		query = query.Preload(p)
	}

	// Get paginated results
	err := query.Offset(offset).Limit(limit).Order("created_at DESC").Find(&payments).Error
	return payments, total, err
}
