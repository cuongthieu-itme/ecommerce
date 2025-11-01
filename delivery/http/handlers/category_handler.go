package handlers

import (
	"net/http"

	"github.com/ecommerce/backend/dto"
	"github.com/ecommerce/backend/usecase"
	"github.com/ecommerce/backend/utils"
	"github.com/gin-gonic/gin"
)

// CategoryHandler handles category requests
type CategoryHandler struct {
	categoryUsecase usecase.CategoryUsecase
	validator       *utils.Validator
}

// NewCategoryHandler creates a new category handler
func NewCategoryHandler(categoryUsecase usecase.CategoryUsecase, validator *utils.Validator) *CategoryHandler {
	return &CategoryHandler{
		categoryUsecase: categoryUsecase,
		validator:       validator,
	}
}

// List godoc
// @Summary List categories
// @Tags categories
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} utils.SuccessResponse{data=[]dto.CategoryDTO}
// @Router /api/v1/categories [get]
func (h *CategoryHandler) List(c *gin.Context) {
	pagination := utils.GetPaginationParams(c)

	categories, meta, err := h.categoryUsecase.List(pagination.Page, pagination.Limit)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusOK, categories, meta)
}

// GetByID godoc
// @Summary Get category by ID
// @Tags categories
// @Produce json
// @Param id path string true "Category ID"
// @Success 200 {object} utils.SuccessResponse{data=dto.CategoryDTO}
// @Failure 404 {object} utils.ErrorResponse
// @Router /api/v1/categories/{id} [get]
func (h *CategoryHandler) GetByID(c *gin.Context) {
	id := c.Param("id")

	category, err := h.categoryUsecase.GetByID(id)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusOK, category, nil)
}

// Create godoc
// @Summary Create category (Admin only)
// @Tags categories
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body dto.CreateCategoryRequest true "Category data"
// @Success 201 {object} utils.SuccessResponse{data=dto.CategoryDTO}
// @Failure 400 {object} utils.ErrorResponse
// @Router /api/v1/categories [post]
func (h *CategoryHandler) Create(c *gin.Context) {
	var req dto.CreateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondValidationError(c, err.Error())
		return
	}

	// Validate request
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.RespondValidationError(c, utils.FormatValidationErrors(err))
		return
	}

	category, err := h.categoryUsecase.Create(&req)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusCreated, category, nil)
}

// Update godoc
// @Summary Update category (Admin only)
// @Tags categories
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path string true "Category ID"
// @Param request body dto.UpdateCategoryRequest true "Category data"
// @Success 200 {object} utils.SuccessResponse{data=dto.CategoryDTO}
// @Failure 400 {object} utils.ErrorResponse
// @Router /api/v1/categories/{id} [put]
func (h *CategoryHandler) Update(c *gin.Context) {
	id := c.Param("id")

	var req dto.UpdateCategoryRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondValidationError(c, err.Error())
		return
	}

	// Validate request
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.RespondValidationError(c, utils.FormatValidationErrors(err))
		return
	}

	category, err := h.categoryUsecase.Update(id, &req)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusOK, category, nil)
}

// Delete godoc
// @Summary Delete category (Admin only)
// @Tags categories
// @Security BearerAuth
// @Param id path string true "Category ID"
// @Success 200 {object} utils.SuccessResponse
// @Failure 404 {object} utils.ErrorResponse
// @Router /api/v1/categories/{id} [delete]
func (h *CategoryHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	if err := h.categoryUsecase.Delete(id); err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusOK, gin.H{"message": "Category deleted successfully"}, nil)
}
