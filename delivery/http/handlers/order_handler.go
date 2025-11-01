package handlers

import (
	"net/http"

	"github.com/ecommerce/backend/domain"
	"github.com/ecommerce/backend/dto"
	"github.com/ecommerce/backend/usecase"
	"github.com/ecommerce/backend/utils"
	"github.com/gin-gonic/gin"
)

// OrderHandler handles order requests
type OrderHandler struct {
	orderUsecase usecase.OrderUsecase
	validator    *utils.Validator
}

// NewOrderHandler creates a new order handler
func NewOrderHandler(orderUsecase usecase.OrderUsecase, validator *utils.Validator) *OrderHandler {
	return &OrderHandler{
		orderUsecase: orderUsecase,
		validator:    validator,
	}
}

// Create godoc
// @Summary Create a new order
// @Tags orders
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreateOrderRequest true "Order data"
// @Success 201 {object} utils.SuccessResponse{data=dto.OrderDTO}
// @Failure 400 {object} utils.ErrorResponse
// @Router /api/v1/orders [post]
func (h *OrderHandler) Create(c *gin.Context) {
	userID := c.GetString("user_id")

	var req dto.CreateOrderRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondValidationError(c, err.Error())
		return
	}

	// Validate request
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.RespondValidationError(c, utils.FormatValidationErrors(err))
		return
	}

	order, err := h.orderUsecase.Create(userID, &req)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusCreated, order, nil)
}

// GetMyOrders godoc
// @Summary Get current user's orders
// @Tags orders
// @Security BearerAuth
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} utils.SuccessResponse{data=[]dto.OrderDTO}
// @Router /api/v1/orders/me [get]
func (h *OrderHandler) GetMyOrders(c *gin.Context) {
	userID := c.GetString("user_id")
	pagination := utils.GetPaginationParams(c)

	orders, meta, err := h.orderUsecase.ListUserOrders(userID, pagination.Page, pagination.Limit)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusOK, orders, meta)
}

// GetByID godoc
// @Summary Get order by ID
// @Tags orders
// @Security BearerAuth
// @Produce json
// @Param id path string true "Order ID"
// @Success 200 {object} utils.SuccessResponse{data=dto.OrderDTO}
// @Failure 404 {object} utils.ErrorResponse
// @Router /api/v1/orders/{id} [get]
func (h *OrderHandler) GetByID(c *gin.Context) {
	id := c.Param("id")
	userID := c.GetString("user_id")
	userRole := c.GetString("user_role")

	isAdmin := userRole == domain.RoleAdmin

	order, err := h.orderUsecase.GetByID(id, userID, isAdmin)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusOK, order, nil)
}

// UpdateStatus godoc
// @Summary Update order status (Admin only)
// @Tags orders
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Order ID"
// @Param request body dto.UpdateOrderStatusRequest true "Status update"
// @Success 200 {object} utils.SuccessResponse{data=dto.OrderDTO}
// @Failure 400 {object} utils.ErrorResponse
// @Router /api/v1/orders/{id}/status [patch]
func (h *OrderHandler) UpdateStatus(c *gin.Context) {
	id := c.Param("id")

	var req dto.UpdateOrderStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondValidationError(c, err.Error())
		return
	}

	// Validate request
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.RespondValidationError(c, utils.FormatValidationErrors(err))
		return
	}

	order, err := h.orderUsecase.UpdateStatus(id, &req)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusOK, order, nil)
}
