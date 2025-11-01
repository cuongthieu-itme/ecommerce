package usecase

import (
	"fmt"

	"github.com/ecommerce/backend/domain"
	"github.com/ecommerce/backend/dto"
	"github.com/ecommerce/backend/repository"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// PaymentUsecase defines the interface for payment use cases
type PaymentUsecase interface {
	CreatePayment(req *dto.CreatePaymentRequest) (*dto.PaymentDTO, error)
	GetByID(id string) (*dto.PaymentDTO, error)
}

// paymentUsecase implements PaymentUsecase
type paymentUsecase struct {
	db          *gorm.DB
	paymentRepo repository.PaymentRepository
	orderRepo   repository.OrderRepository
}

// NewPaymentUsecase creates a new payment usecase
func NewPaymentUsecase(db *gorm.DB, paymentRepo repository.PaymentRepository, orderRepo repository.OrderRepository) PaymentUsecase {
	return &paymentUsecase{
		db:          db,
		paymentRepo: paymentRepo,
		orderRepo:   orderRepo,
	}
}

// CreatePayment creates a new payment with idempotency support
func (u *paymentUsecase) CreatePayment(req *dto.CreatePaymentRequest) (*dto.PaymentDTO, error) {
	// Check idempotency: if payment with this key exists, return it
	existingPayment, err := u.paymentRepo.FindByIdempotencyKey(req.IdempotencyKey)
	if err == nil && existingPayment != nil {
		return dto.ToPaymentDTO(existingPayment), nil
	}

	var payment *domain.Payment

	// Use transaction for payment creation
	err = u.db.Transaction(func(tx *gorm.DB) error {
		// Get order
		order, err := u.orderRepo.FindByID(req.OrderID)
		if err != nil {
			return err
		}

		// Check if order is pending
		if order.Status != domain.OrderStatusPending {
			return domain.ErrInvalidOrderStatus
		}

		// Check if payment already exists for this order
		existingOrderPayment, _ := u.paymentRepo.FindByOrderID(req.OrderID)
		if existingOrderPayment != nil {
			return domain.ErrPaymentAlreadyExists
		}

		// Mock payment processing
		// In production, this would call a real payment gateway
		transactionID := fmt.Sprintf("TXN-%s", uuid.New().String()[:8])

		// Create payment
		payment = &domain.Payment{
			OrderID:        req.OrderID,
			Amount:         order.TotalPrice,
			Status:         domain.PaymentStatusCompleted, // Mock success
			IdempotencyKey: req.IdempotencyKey,
			PaymentMethod:  req.PaymentMethod,
			TransactionID:  transactionID,
		}

		if err := tx.Create(payment).Error; err != nil {
			return err
		}

		// Update order status
		if err := u.orderRepo.UpdateStatus(req.OrderID, domain.OrderStatusPaid); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, err
	}

	// Fetch payment with relations
	payment, err = u.paymentRepo.FindByID(payment.ID, "Order")
	if err != nil {
		return nil, err
	}

	return dto.ToPaymentDTO(payment), nil
}

// GetByID gets a payment by ID
func (u *paymentUsecase) GetByID(id string) (*dto.PaymentDTO, error) {
	payment, err := u.paymentRepo.FindByID(id, "Order")
	if err != nil {
		return nil, err
	}
	return dto.ToPaymentDTO(payment), nil
}
