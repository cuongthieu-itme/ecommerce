package domain

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Order status constants
const (
	OrderStatusPending    = "pending"
	OrderStatusPaid       = "paid"
	OrderStatusProcessing = "processing"
	OrderStatusShipped    = "shipped"
	OrderStatusDelivered  = "delivered"
	OrderStatusCancelled  = "cancelled"
)

// Order represents an order entity
type Order struct {
	ID         string          `json:"id" gorm:"type:varchar(36);primaryKey"`
	UserID     string          `json:"user_id" gorm:"type:varchar(36);index;not null"`
	User       *User           `json:"user,omitempty" gorm:"foreignKey:UserID"`
	Status     string          `json:"status" gorm:"type:varchar(50);default:'pending';not null"`
	TotalPrice decimal.Decimal `json:"total_price" gorm:"type:decimal(10,2);not null"`
	Items      []OrderItem     `json:"items,omitempty" gorm:"foreignKey:OrderID"`
	CreatedAt  time.Time       `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt  time.Time       `json:"updated_at" gorm:"autoUpdateTime"`
}

// TableName specifies the table name for GORM
func (Order) TableName() string {
	return "orders"
}

// BeforeCreate hook to generate UUID
func (o *Order) BeforeCreate() error {
	if o.ID == "" {
		o.ID = uuid.New().String()
	}
	return nil
}

// OrderItem represents an order item
type OrderItem struct {
	ID        string          `json:"id" gorm:"type:varchar(36);primaryKey"`
	OrderID   string          `json:"order_id" gorm:"type:varchar(36);index;not null"`
	ProductID string          `json:"product_id" gorm:"type:varchar(36);index;not null"`
	Product   *Product        `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	Quantity  int             `json:"quantity" gorm:"type:int;not null"`
	Price     decimal.Decimal `json:"price" gorm:"type:decimal(10,2);not null"` // Snapshot of product price at order time
	CreatedAt time.Time       `json:"created_at" gorm:"autoCreateTime"`
}

// TableName specifies the table name for GORM
func (OrderItem) TableName() string {
	return "order_items"
}

// BeforeCreate hook to generate UUID
func (oi *OrderItem) BeforeCreate() error {
	if oi.ID == "" {
		oi.ID = uuid.New().String()
	}
	return nil
}

// Subtotal calculates the subtotal for this order item
func (oi *OrderItem) Subtotal() decimal.Decimal {
	return oi.Price.Mul(decimal.NewFromInt(int64(oi.Quantity)))
}
