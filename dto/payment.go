package dto

import (
	"time"

	"github.com/ecommerce/backend/domain"
	"github.com/shopspring/decimal"
)

// PaymentDTO represents payment data transfer object
type PaymentDTO struct {
	ID             string          `json:"id"`
	OrderID        string          `json:"order_id"`
	Order          *OrderDTO       `json:"order,omitempty"`
	Amount         decimal.Decimal `json:"amount"`
	Status         string          `json:"status"`
	IdempotencyKey string          `json:"idempotency_key"`
	PaymentMethod  string          `json:"payment_method"`
	TransactionID  string          `json:"transaction_id"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// CreatePaymentRequest represents create payment request
type CreatePaymentRequest struct {
	OrderID        string `json:"order_id" validate:"required"`
	IdempotencyKey string `json:"idempotency_key" validate:"required"`
	PaymentMethod  string `json:"payment_method" validate:"required,oneof=credit_card debit_card paypal bank_transfer"`
}

// ToPaymentDTO converts domain.Payment to PaymentDTO
func ToPaymentDTO(payment *domain.Payment) *PaymentDTO {
	if payment == nil {
		return nil
	}
	return &PaymentDTO{
		ID:             payment.ID,
		OrderID:        payment.OrderID,
		Order:          ToOrderDTO(payment.Order),
		Amount:         payment.Amount,
		Status:         payment.Status,
		IdempotencyKey: payment.IdempotencyKey,
		PaymentMethod:  payment.PaymentMethod,
		TransactionID:  payment.TransactionID,
		CreatedAt:      payment.CreatedAt,
		UpdatedAt:      payment.UpdatedAt,
	}
}

// ToPaymentDTOList converts slice of domain.Payment to slice of PaymentDTO
func ToPaymentDTOList(payments []domain.Payment) []PaymentDTO {
	dtos := make([]PaymentDTO, len(payments))
	for i, payment := range payments {
		dtos[i] = *ToPaymentDTO(&payment)
	}
	return dtos
}
