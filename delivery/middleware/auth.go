package middleware

import (
	"strings"

	"github.com/ecommerce/backend/domain"
	"github.com/ecommerce/backend/utils"
	"github.com/gin-gonic/gin"
)

// AuthMiddleware creates an authentication middleware
func AuthMiddleware(jwtManager *utils.JWTManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			utils.RespondError(c, utils.NewAppError(
				utils.ErrCodeUnauthorized,
				"Authorization header is required",
				401,
				nil,
			))
			c.Abort()
			return
		}

		// Extract token from "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			utils.RespondError(c, utils.NewAppError(
				utils.ErrCodeUnauthorized,
				"Invalid authorization header format",
				401,
				nil,
			))
			c.Abort()
			return
		}

		token := parts[1]

		// Validate token
		claims, err := jwtManager.ValidateToken(token)
		if err != nil {
			utils.RespondError(c, utils.NewAppError(
				utils.ErrCodeUnauthorized,
				"Invalid or expired token",
				401,
				nil,
			))
			c.Abort()
			return
		}

		// Set user info in context
		c.Set("user_id", claims.UserID)
		c.Set("user_email", claims.Email)
		c.Set("user_role", claims.Role)

		c.Next()
	}
}

// AdminMiddleware checks if the user is an admin
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, exists := c.Get("user_role")
		if !exists || role != domain.RoleAdmin {
			utils.RespondError(c, utils.NewAppError(
				utils.ErrCodeForbidden,
				"Admin access required",
				403,
				nil,
			))
			c.Abort()
			return
		}

		c.Next()
	}
}
