package handlers

import (
	"net/http"

	"github.com/ecommerce/backend/dto"
	"github.com/ecommerce/backend/usecase"
	"github.com/ecommerce/backend/utils"
	"github.com/gin-gonic/gin"
)

// ProductHandler handles product requests
type ProductHandler struct {
	productUsecase usecase.ProductUsecase
	validator      *utils.Validator
}

// NewProductHandler creates a new product handler
func NewProductHandler(productUsecase usecase.ProductUsecase, validator *utils.Validator) *ProductHandler {
	return &ProductHandler{
		productUsecase: productUsecase,
		validator:      validator,
	}
}

// List godoc
// @Summary List products
// @Tags products
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} utils.SuccessResponse{data=[]dto.ProductDTO}
// @Router /api/v1/products [get]
func (h *ProductHandler) List(c *gin.Context) {
	pagination := utils.GetPaginationParams(c)

	products, meta, err := h.productUsecase.List(pagination.Page, pagination.Limit)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusOK, products, meta)
}

// GetByID godoc
// @Summary Get product by ID
// @Tags products
// @Produce json
// @Param id path string true "Product ID"
// @Success 200 {object} utils.SuccessResponse{data=dto.ProductDTO}
// @Failure 404 {object} utils.ErrorResponse
// @Router /api/v1/products/{id} [get]
func (h *ProductHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	product, err := h.productUsecase.GetByID(id)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusOK, product, nil)
}

// Create godoc
// @Summary Create product (Admin only)
// @Tags products
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreateProductRequest true "Product data"
// @Success 201 {object} utils.SuccessResponse{data=dto.ProductDTO}
// @Failure 400 {object} utils.ErrorResponse
// @Router /api/v1/products [post]
func (h *ProductHandler) Create(c *gin.Context) {
	var req dto.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondValidationError(c, err.Error())
		return
	}

	// Validate request
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.RespondValidationError(c, utils.FormatValidationErrors(err))
		return
	}

	product, err := h.productUsecase.Create(&req)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusCreated, product, nil)
}

// Update godoc
// @Summary Update product (Admin only)
// @Tags products
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Product ID"
// @Param request body dto.UpdateProductRequest true "Product data"
// @Success 200 {object} utils.SuccessResponse{data=dto.ProductDTO}
// @Failure 400 {object} utils.ErrorResponse
// @Router /api/v1/products/{id} [put]
func (h *ProductHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req dto.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondValidationError(c, err.Error())
		return
	}

	// Validate request
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.RespondValidationError(c, utils.FormatValidationErrors(err))
		return
	}

	product, err := h.productUsecase.Update(id, &req)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusOK, product, nil)
}

// Delete godoc
// @Summary Delete product (Admin only)
// @Tags products
// @Security BearerAuth
// @Param id path string true "Product ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 404 {object} utils.ErrorResponse
// @Router /api/v1/products/{id} [delete]
func (h *ProductHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := h.productUsecase.Delete(id); err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusOK, gin.H{"message": "Product deleted successfully"}, nil)
}
