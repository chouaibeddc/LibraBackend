// internale/middleware/auth.go
//
// ─────────────────────────────────────────────────────────────────────────────
//  LIBRA — Auth Middleware
//  Validates the Authorization: Bearer <token> header.
//  On success, sets "userID" and "email" in the Gin context.
//  Use AuthMiddleware() on any route group that requires authentication.
// ─────────────────────────────────────────────────────────────────────────────

package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"LibraBackend/internale/utils"
)

// AuthMiddleware returns a Gin handler that enforces JWT authentication.
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header is required",
			})
			return
		}

		// Expect "Bearer <token>"
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Authorization header format must be: Bearer <token>",
			})
			return
		}

		claims, err := utils.ValidateToken(parts[1])
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": "Invalid or expired token",
			})
			return
		}

		// Inject into context so controllers can read it
		c.Set("userID", claims.UserID)
		c.Set("email", claims.Email)

		c.Next()
	}
}
