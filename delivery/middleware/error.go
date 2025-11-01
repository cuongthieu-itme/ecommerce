package middleware

import (
	"net/http"

	"github.com/ecommerce/backend/utils"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// ErrorHandler handles panics and converts them to proper error responses
func ErrorHandler(logger *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				// Log the panic
				logger.Error("Panic recovered",
					zap.Any("error", err),
					zap.String("path", c.Request.URL.Path),
					zap.String("method", c.Request.Method),
				)

				// Send error response
				utils.RespondError(c, utils.NewAppError(
					utils.ErrCodeInternal,
					"Internal server error",
					http.StatusInternalServerError,
					nil,
				))

				c.Abort()
			}
		}()

		c.Next()
	}
}
