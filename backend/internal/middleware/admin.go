package middleware

import (
	"projectchand/internal/db"

	"github.com/gin-gonic/gin"
)

// AdminMiddleware checks if the current user has admin role.
// Requires AuthMiddleware to run first to set userID in context.
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		userID := c.GetInt("userID")

		isAdmin, err := db.IsAdmin(c.Request.Context(), userID)
		if err != nil || !isAdmin {
			c.JSON(403, gin.H{"error": "Admin access required"})
			c.Abort()
			return
		}

		c.Next()
	}
}
