package dto

import (
	"time"

	"github.com/ecommerce/backend/domain"
	"github.com/shopspring/decimal"
)

// OrderDTO represents order data transfer object
type OrderDTO struct {
	ID         string          `json:"id"`
	UserID     string          `json:"user_id"`
	User       *UserDTO        `json:"user,omitempty"`
	Status     string          `json:"status"`
	TotalPrice decimal.Decimal `json:"total_price"`
	Items      []OrderItemDTO  `json:"items,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

// OrderItemDTO represents order item data transfer object
type OrderItemDTO struct {
	ID        string          `json:"id"`
	OrderID   string          `json:"order_id"`
	ProductID string          `json:"product_id"`
	Product   *ProductDTO     `json:"product,omitempty"`
	Quantity  int             `json:"quantity"`
	Price     decimal.Decimal `json:"price"`
	CreatedAt time.Time       `json:"created_at"`
}

// CreateOrderRequest represents create order request
type CreateOrderRequest struct {
	Items []CreateOrderItemRequest `json:"items" validate:"required,min=1,dive"`
}

// CreateOrderItemRequest represents create order item request
type CreateOrderItemRequest struct {
	ProductID string `json:"product_id" validate:"required"`
	Quantity  int    `json:"quantity" validate:"required,gte=1"`
}

// UpdateOrderStatusRequest represents update order status request
type UpdateOrderStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=pending paid processing shipped delivered cancelled"`
}

// ToOrderDTO converts domain.Order to OrderDTO
func ToOrderDTO(order *domain.Order) *OrderDTO {
	if order == nil {
		return nil
	}

	dto := &OrderDTO{
		ID:         order.ID,
		UserID:     order.UserID,
		User:       ToUserDTO(order.User),
		Status:     order.Status,
		TotalPrice: order.TotalPrice,
		CreatedAt:  order.CreatedAt,
		UpdatedAt:  order.UpdatedAt,
	}

	if order.Items != nil {
		dto.Items = ToOrderItemDTOList(order.Items)
	}

	return dto
}

// ToOrderDTOList converts slice of domain.Order to slice of OrderDTO
func ToOrderDTOList(orders []domain.Order) []OrderDTO {
	dtos := make([]OrderDTO, len(orders))
	for i, order := range orders {
		dtos[i] = *ToOrderDTO(&order)
	}
	return dtos
}

// ToOrderItemDTO converts domain.OrderItem to OrderItemDTO
func ToOrderItemDTO(item *domain.OrderItem) *OrderItemDTO {
	if item == nil {
		return nil
	}
	return &OrderItemDTO{
		ID:        item.ID,
		OrderID:   item.OrderID,
		ProductID: item.ProductID,
		Product:   ToProductDTO(item.Product),
		Quantity:  item.Quantity,
		Price:     item.Price,
		CreatedAt: item.CreatedAt,
	}
}

// ToOrderItemDTOList converts slice of domain.OrderItem to slice of OrderItemDTO
func ToOrderItemDTOList(items []domain.OrderItem) []OrderItemDTO {
	dtos := make([]OrderItemDTO, len(items))
	for i, item := range items {
		dtos[i] = *ToOrderItemDTO(&item)
	}
	return dtos
}
