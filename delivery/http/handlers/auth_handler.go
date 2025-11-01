package handlers

import (
	"net/http"

	"github.com/ecommerce/backend/dto"
	"github.com/ecommerce/backend/usecase"
	"github.com/ecommerce/backend/utils"
	"github.com/gin-gonic/gin"
)

// AuthHandler handles authentication requests
type AuthHandler struct {
	authUsecase usecase.AuthUsecase
	validator   *utils.Validator
}

// NewAuthHandler creates a new auth handler
func NewAuthHandler(authUsecase usecase.AuthUsecase, validator *utils.Validator) *AuthHandler {
	return &AuthHandler{
		authUsecase: authUsecase,
		validator:   validator,
	}
}

// Register godoc
// @Summary Register a new user
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RegisterRequest true "Register request"
// @Success 201 {object} utils.SuccessResponse{data=dto.AuthResponse}
// @Failure 400 {object} utils.ErrorResponse
// @Router /api/v1/register [post]
func (h *AuthHandler) Register(c *gin.Context) {
	var req dto.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondValidationError(c, err.Error())
		return
	}

	// Validate request
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.RespondValidationError(c, utils.FormatValidationErrors(err))
		return
	}

	// Register user
	response, err := h.authUsecase.Register(&req)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusCreated, response, nil)
}

// Login godoc
// @Summary Login user
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.LoginRequest true "Login request"
// @Success 200 {object} utils.SuccessResponse{data=dto.AuthResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Router /api/v1/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondValidationError(c, err.Error())
		return
	}

	// Validate request
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.RespondValidationError(c, utils.FormatValidationErrors(err))
		return
	}

	// Login user
	response, err := h.authUsecase.Login(&req)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusOK, response, nil)
}

// RefreshToken godoc
// @Summary Refresh access token
// @Tags auth
// @Accept json
// @Produce json
// @Param request body dto.RefreshTokenRequest true "Refresh token request"
// @Success 200 {object} utils.SuccessResponse{data=dto.AuthResponse}
// @Failure 401 {object} utils.ErrorResponse
// @Router /api/v1/refresh [post]
func (h *AuthHandler) RefreshToken(c *gin.Context) {
	var req dto.RefreshTokenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondValidationError(c, err.Error())
		return
	}

	// Validate request
	if err := h.validator.ValidateStruct(&req); err != nil {
		utils.RespondValidationError(c, utils.FormatValidationErrors(err))
		return
	}

	// Refresh token
	response, err := h.authUsecase.RefreshToken(&req)
	if err != nil {
		utils.RespondError(c, utils.MapDomainError(err))
		return
	}

	utils.RespondSuccess(c, http.StatusOK, response, nil)
}
