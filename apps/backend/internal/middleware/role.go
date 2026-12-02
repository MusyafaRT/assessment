package middleware

import (
	"context"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
)

// RequireRole memeriksa users.role (via lookup) dan hanya meloloskan role
// yang terdaftar. Dijalankan setelah middleware Auth.
func RequireRole(lookup func(ctx context.Context, userID string) (string, error), roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := UserIDFromContext(c)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
			return
		}
		role, err := lookup(c.Request.Context(), userID)
		if err != nil || !slices.Contains(roles, role) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "forbidden"})
			return
		}
		c.Next()
	}
}
