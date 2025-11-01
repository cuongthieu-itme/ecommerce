package utils

import (
	"github.com/gin-gonic/gin"
)

// SuccessResponse represents a successful API response
type SuccessResponse struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Meta    interface{} `json:"meta,omitempty"`
}

// ErrorResponse represents an error API response
type ErrorResponse struct {
	Success   bool        `json:"success"`
	ErrorCode ErrorCode   `json:"error_code"`
	Message   string      `json:"message"`
	Details   interface{} `json:"details,omitempty"`
}

// RespondSuccess sends a successful response
func RespondSuccess(c *gin.Context, statusCode int, data interface{}, meta interface{}) {
	response := SuccessResponse{
		Success: true,
		Data:    data,
		Meta:    meta,
	}
	c.JSON(statusCode, response)
}

// RespondError sends an error response
func RespondError(c *gin.Context, appError *AppError) {
	response := ErrorResponse{
		Success:   false,
		ErrorCode: appError.Code,
		Message:   appError.Message,
		Details:   appError.Details,
	}
	c.JSON(appError.HTTPStatus, response)
}

// RespondValidationError sends a validation error response
func RespondValidationError(c *gin.Context, details interface{}) {
	response := ErrorResponse{
		Success:   false,
		ErrorCode: ErrCodeValidation,
		Message:   "Validation failed",
		Details:   details,
	}
	c.JSON(400, response)
}
