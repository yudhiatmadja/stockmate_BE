package middleware

import (
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

// RequireOwner allows only owner role (plus admin_app bypass).
func RequireOwner() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := Role(c)
		if role == "admin_app" {
			c.Next()
			return
		}
		if role != "owner" {
			utils.Error(c, 403, "khusus owner, staff kasir tidak punya akses")
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireOwnerOrStaff allows owner and staff, blocks others.
func RequireOwnerOrStaff() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := Role(c)
		if role == "owner" || role == "staff" || role == "admin_app" {
			c.Next()
			return
		}
		utils.Error(c, 403, "akses ditolak")
		c.Abort()
		return
	}
}
