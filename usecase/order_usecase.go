package usecase

import (
	"github.com/ecommerce/backend/domain"
	"github.com/ecommerce/backend/dto"
	"github.com/ecommerce/backend/repository"
	"github.com/ecommerce/backend/utils"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// OrderUsecase defines the interface for order use cases
type OrderUsecase interface {
	Create(userID string, req *dto.CreateOrderRequest) (*dto.OrderDTO, error)
	GetByID(id, userID string, isAdmin bool) (*dto.OrderDTO, error)
	ListUserOrders(userID string, page, limit int) ([]dto.OrderDTO, *utils.PaginationMeta, error)
	ListAll(page, limit int) ([]dto.OrderDTO, *utils.PaginationMeta, error)
	UpdateStatus(id string, req *dto.UpdateOrderStatusRequest) (*dto.OrderDTO, error)
}

// orderUsecase implements OrderUsecase
type orderUsecase struct {
	db          *gorm.DB
	orderRepo   repository.OrderRepository
	productRepo repository.ProductRepository
}

// NewOrderUsecase creates a new order usecase
func NewOrderUsecase(db *gorm.DB, orderRepo repository.OrderRepository, productRepo repository.ProductRepository) OrderUsecase {
	return &orderUsecase{
		db:          db,
		orderRepo:   orderRepo,
		productRepo: productRepo,
	}
}

// Create creates a new order with transaction
func (u *orderUsecase) Create(userID string, req *dto.CreateOrderRequest) (*dto.OrderDTO, error) {
	if len(req.Items) == 0 {
		return nil, domain.ErrEmptyCart
	}

	var order *domain.Order

	// Use transaction for order creation
	err := u.db.Transaction(func(tx *gorm.DB) error {
		var totalPrice decimal.Decimal = decimal.Zero
		orderItems := make([]domain.OrderItem, 0, len(req.Items))

		// Process each item
		for _, item := range req.Items {
			// Get product
			product, err := u.productRepo.FindByID(item.ProductID)
			if err != nil {
				return err
			}

			// Check stock
			if product.Stock < item.Quantity {
				return domain.ErrInsufficientStock
			}

			// Decrement stock atomically
			if err := u.productRepo.DecrementStock(product.ID, item.Quantity); err != nil {
				return err
			}

			// Create order item
			orderItem := domain.OrderItem{
				ProductID: product.ID,
				Quantity:  item.Quantity,
				Price:     product.Price, // Snapshot price at order time
			}
			orderItems = append(orderItems, orderItem)

			// Calculate total
			totalPrice = totalPrice.Add(orderItem.Subtotal())
		}

		// Create order
		order = &domain.Order{
			UserID:     userID,
			Status:     domain.OrderStatusPending,
			TotalPrice: totalPrice,
			Items:      orderItems,
		}

		return tx.Create(order).Error
	})

	if err != nil {
		return nil, err
	}

	// Fetch order with relations
	order, err = u.orderRepo.FindByID(order.ID, "Items", "Items.Product")
	if err != nil {
		return nil, err
	}

	return dto.ToOrderDTO(order), nil
}

// GetByID gets an order by ID
func (u *orderUsecase) GetByID(id, userID string, isAdmin bool) (*dto.OrderDTO, error) {
	order, err := u.orderRepo.FindByID(id, "Items", "Items.Product", "User")
	if err != nil {
		return nil, err
	}

	// Check authorization: user can only view their own orders unless admin
	if !isAdmin && order.UserID != userID {
		return nil, domain.ErrForbidden
	}

	return dto.ToOrderDTO(order), nil
}

// ListUserOrders lists orders for a specific user
func (u *orderUsecase) ListUserOrders(userID string, page, limit int) ([]dto.OrderDTO, *utils.PaginationMeta, error) {
	offset := (page - 1) * limit
	orders, total, err := u.orderRepo.FindByUserID(userID, offset, limit, "Items", "Items.Product")
	if err != nil {
		return nil, nil, err
	}

	return dto.ToOrderDTOList(orders), utils.NewPaginationMeta(total, page, limit), nil
}

// ListAll lists all orders (admin only)
func (u *orderUsecase) ListAll(page, limit int) ([]dto.OrderDTO, *utils.PaginationMeta, error) {
	offset := (page - 1) * limit
	orders, total, err := u.orderRepo.List(offset, limit, "Items", "Items.Product", "User")
	if err != nil {
		return nil, nil, err
	}

	return dto.ToOrderDTOList(orders), utils.NewPaginationMeta(total, page, limit), nil
}

// UpdateStatus updates order status
func (u *orderUsecase) UpdateStatus(id string, req *dto.UpdateOrderStatusRequest) (*dto.OrderDTO, error) {
	order, err := u.orderRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	// Validate status transition
	validStatuses := map[string]bool{
		domain.OrderStatusPending:    true,
		domain.OrderStatusPaid:       true,
		domain.OrderStatusProcessing: true,
		domain.OrderStatusShipped:    true,
		domain.OrderStatusDelivered:  true,
		domain.OrderStatusCancelled:  true,
	}

	if !validStatuses[req.Status] {
		return nil, domain.ErrInvalidOrderStatus
	}

	if err := u.orderRepo.UpdateStatus(id, req.Status); err != nil {
		return nil, err
	}

	// Fetch updated order
	order, err = u.orderRepo.FindByID(id, "Items", "Items.Product")
	if err != nil {
		return nil, err
	}

	return dto.ToOrderDTO(order), nil
}
