package middleware

import (
	"strings"

	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

// Auth parses JWT Bearer token and sets user_id, tenant_id, role in context.
func Auth() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.GetHeader("Authorization")
		if h == "" || !strings.HasPrefix(h, "Bearer ") {
			utils.Error(c, 401, "missing bearer token")
			c.Abort()
			return
		}
		claims, err := utils.Parse(strings.TrimPrefix(h, "Bearer "))
		if err != nil {
			utils.Error(c, 401, "invalid token")
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("tenant_id", claims.TenantID)
		c.Set("role", claims.Role)
		c.Next()
	}
}

// TenantID returns tenant_id from gin context (empty for admin_app).
func TenantID(c *gin.Context) string {
	if v, ok := c.Get("tenant_id"); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// UserID returns user_id from gin context.
func UserID(c *gin.Context) string {
	if v, ok := c.Get("user_id"); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

// Role returns role from gin context.
func Role(c *gin.Context) string {
	if v, ok := c.Get("role"); ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}
