package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Payment status constants
const (
	PaymentStatusPending   = "pending"
	PaymentStatusCompleted = "completed"
	PaymentStatusFailed    = "failed"
	PaymentStatusRefunded  = "refunded"
)

// Payment represents a payment entity
type Payment struct {
	ID             string          `json:"id" gorm:"type:varchar(36);primaryKey"`
	OrderID        string          `json:"order_id" gorm:"type:varchar(36);uniqueIndex;not null"`
	Order          *Order          `json:"order,omitempty" gorm:"foreignKey:OrderID"`
	Amount         decimal.Decimal `json:"amount" gorm:"type:decimal(10,2);not null"`
	Status         string          `json:"status" gorm:"type:varchar(50);default:'pending';not null"`
	IdempotencyKey string          `json:"idempotency_key" gorm:"type:varchar(255);uniqueIndex;not null"`
	PaymentMethod  string          `json:"payment_method" gorm:"type:varchar(50);not null"`
	TransactionID  string          `json:"transaction_id" gorm:"type:varchar(255)"`
	CreatedAt      time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt      time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName specifies the table name for GORM
func (Payment) TableName() string {
	return "payments"
}

// BeforeCreate hook to generate UUID
func (p *Payment) BeforeCreate() error {
	if p.ID == "" {
		p.ID = uuid.New().String()
	}
	return nil
}
