package middleware

import (
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

// AdminOnly allows only role admin_app.
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		if Role(c) != "admin_app" {
			utils.Error(c, 403, "admin only")
			c.Abort()
			return
		}
		c.Next()
	}
}
