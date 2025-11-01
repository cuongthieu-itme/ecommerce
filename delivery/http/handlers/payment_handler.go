package handlers

import (
	"net/http"

	"github.com/ecommerce/backend/dto"
	"github.com/ecommerce/backend/usecase"
	"github.com/ecommerce/backend/utils"
	"github.com/gin-gonic/gin"
)

// PaymentHandler handles payment requests
type PaymentHandler struct {
	paymentUsecase usecase.PaymentUsecase
	validator      *utils.Validator
}

// NewPaymentHandler creates a new payment handler
func NewPaymentHandler(paymentUsecase usecase.PaymentUsecase, validator *utils.Validator) *PaymentHandler {
	return &PaymentHandler{
		paymentUsecase: paymentUsecase,
		validator:      validator,
	}
}

// CreatePayment godoc
// @Summary Create a payment (mock)
// @Tags payments
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreatePaymentRequest true "Payment data"
// @Success 201 {object} utils.SuccessResponse{data=dto.PaymentDTO}
// @Failure 400 {object} utils.ErrorResponse
// @Router /api/v1/payments/mock [post]
func (h *PaymentHandler) CreatePayment(c *gin.Context) {
	var req dto.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondValidationError(c, err.Error())
		return
	}

	// Validate request
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.RespondValidationError(c, utils.FormatValidationErrors(err))
		return
	}

	payment, err := h.paymentUsecase.CreatePayment(&req)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusCreated, payment, nil)
}
