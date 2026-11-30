package middleware

import (
	"stockmate-backend/config"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

// RequireSubscription blocks write when paid subscription expired.
// Read (GET) always allowed. Trial expired is auto downgraded to free.
func RequireSubscription() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.Method == "GET" || c.Request.Method == "HEAD" || c.Request.Method == "OPTIONS" {
			c.Next()
			return
		}
		tenantID := TenantID(c)
		if tenantID == "" {
			c.Next()
			return
		}
		var t models.Tenant
		if err := config.DB.Where("id = ?", tenantID).First(&t).Error; err != nil {
			c.Next()
			return
		}
		if t.SubscriptionStatus == "expired" {
			utils.Error(c, 402, "langganan habis, perpanjang Rp25.000 per bulan untuk lanjut")
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequirePro blocks access to pro only features for free plan.
func RequirePro() gin.HandlerFunc {
	return func(c *gin.Context) {
		tenantID := TenantID(c)
		if tenantID == "" {
			c.Next()
			return
		}
		var t models.Tenant
		if err := config.DB.Where("id = ?", tenantID).First(&t).Error; err != nil {
			c.Next()
			return
		}
		if !t.IsPro() {
			utils.Error(c, 402, "fitur ini khusus trial dan pro, upgrade untuk buka akses")
			c.Abort()
			return
		}
		c.Next()
	}
}
