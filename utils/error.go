package utils

import (
	"errors"
	"net/http"

	"github.com/ecommerce/backend/domain"
)

// ErrorCode represents error codes
type ErrorCode string

const (
	// General error codes
	ErrCodeInternal     ErrorCode = "INTERNAL_ERROR"
	ErrCodeBadRequest   ErrorCode = "BAD_REQUEST"
	ErrCodeNotFound     ErrorCode = "NOT_FOUND"
	ErrCodeUnauthorized ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden    ErrorCode = "FORBIDDEN"
	ErrCodeValidation   ErrorCode = "VALIDATION_ERROR"

	// User error codes
	ErrCodeUserNotFound       ErrorCode = "USER_NOT_FOUND"
	ErrCodeUserAlreadyExists  ErrorCode = "USER_ALREADY_EXISTS"
	ErrCodeInvalidCredentials ErrorCode = "INVALID_CREDENTIALS"

	// Product error codes
	ErrCodeProductNotFound      ErrorCode = "PRODUCT_NOT_FOUND"
	ErrCodeProductAlreadyExists ErrorCode = "PRODUCT_ALREADY_EXISTS"
	ErrCodeInsufficientStock    ErrorCode = "INSUFFICIENT_STOCK"

	// Category error codes
	ErrCodeCategoryNotFound      ErrorCode = "CATEGORY_NOT_FOUND"
	ErrCodeCategoryAlreadyExists ErrorCode = "CATEGORY_ALREADY_EXISTS"

	// Order error codes
	ErrCodeOrderNotFound      ErrorCode = "ORDER_NOT_FOUND"
	ErrCodeInvalidOrderStatus ErrorCode = "INVALID_ORDER_STATUS"
	ErrCodeEmptyCart          ErrorCode = "EMPTY_CART"

	// Payment error codes
	ErrCodePaymentNotFound       ErrorCode = "PAYMENT_NOT_FOUND"
	ErrCodePaymentAlreadyExists  ErrorCode = "PAYMENT_ALREADY_EXISTS"
	ErrCodePaymentFailed         ErrorCode = "PAYMENT_FAILED"
	ErrCodeInvalidIdempotencyKey ErrorCode = "INVALID_IDEMPOTENCY_KEY"
)

// AppError represents application error with HTTP status and error code
type AppError struct {
	Code       ErrorCode   `json:"error_code"`
	Message    string      `json:"message"`
	HTTPStatus int         `json:"-"`
	Details    interface{} `json:"details,omitempty"`
}

// Error implements error interface
func (e *AppError) Error() string {
	return e.Message
}

// NewAppError creates a new AppError
func NewAppError(code ErrorCode, message string, httpStatus int, details interface{}) *AppError {
	return &AppError{
		Code:       code,
		Message:    message,
		HTTPStatus: httpStatus,
		Details:    details,
	}
}

// MapDomainError maps domain errors to AppError
func MapDomainError(err error) *AppError {
	switch {
	case errors.Is(err, domain.ErrUserNotFound):
		return NewAppError(ErrCodeUserNotFound, err.Error(), http.StatusNotFound, nil)
	case errors.Is(err, domain.ErrUserAlreadyExists):
		return NewAppError(ErrCodeUserAlreadyExists, err.Error(), http.StatusConflict, nil)
	case errors.Is(err, domain.ErrInvalidCredentials):
		return NewAppError(ErrCodeInvalidCredentials, err.Error(), http.StatusUnauthorized, nil)
	case errors.Is(err, domain.ErrUnauthorized):
		return NewAppError(ErrCodeUnauthorized, err.Error(), http.StatusUnauthorized, nil)
	case errors.Is(err, domain.ErrForbidden):
		return NewAppError(ErrCodeForbidden, err.Error(), http.StatusForbidden, nil)
	case errors.Is(err, domain.ErrProductNotFound):
		return NewAppError(ErrCodeProductNotFound, err.Error(), http.StatusNotFound, nil)
	case errors.Is(err, domain.ErrProductAlreadyExists):
		return NewAppError(ErrCodeProductAlreadyExists, err.Error(), http.StatusConflict, nil)
	case errors.Is(err, domain.ErrInsufficientStock):
		return NewAppError(ErrCodeInsufficientStock, err.Error(), http.StatusBadRequest, nil)
	case errors.Is(err, domain.ErrCategoryNotFound):
		return NewAppError(ErrCodeCategoryNotFound, err.Error(), http.StatusNotFound, nil)
	case errors.Is(err, domain.ErrCategoryAlreadyExists):
		return NewAppError(ErrCodeCategoryAlreadyExists, err.Error(), http.StatusConflict, nil)
	case errors.Is(err, domain.ErrOrderNotFound):
		return NewAppError(ErrCodeOrderNotFound, err.Error(), http.StatusNotFound, nil)
	case errors.Is(err, domain.ErrInvalidOrderStatus):
		return NewAppError(ErrCodeInvalidOrderStatus, err.Error(), http.StatusBadRequest, nil)
	case errors.Is(err, domain.ErrEmptyCart):
		return NewAppError(ErrCodeEmptyCart, err.Error(), http.StatusBadRequest, nil)
	case errors.Is(err, domain.ErrPaymentNotFound):
		return NewAppError(ErrCodePaymentNotFound, err.Error(), http.StatusNotFound, nil)
	case errors.Is(err, domain.ErrPaymentAlreadyExists):
		return NewAppError(ErrCodePaymentAlreadyExists, err.Error(), http.StatusConflict, nil)
	case errors.Is(err, domain.ErrPaymentFailed):
		return NewAppError(ErrCodePaymentFailed, err.Error(), http.StatusPaymentRequired, nil)
	case errors.Is(err, domain.ErrInvalidIdempotencyKey):
		return NewAppError(ErrCodeInvalidIdempotencyKey, err.Error(), http.StatusBadRequest, nil)
	case errors.Is(err, domain.ErrValidationFailed):
		return NewAppError(ErrCodeValidation, err.Error(), http.StatusBadRequest, nil)
	case errors.Is(err, domain.ErrBadRequest):
		return NewAppError(ErrCodeBadRequest, err.Error(), http.StatusBadRequest, nil)
	case errors.Is(err, domain.ErrNotFound):
		return NewAppError(ErrCodeNotFound, err.Error(), http.StatusNotFound, nil)
	default:
		return NewAppError(ErrCodeInternal, "Internal server error", http.StatusInternalServerError, nil)
	}
}
