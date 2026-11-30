package handlers

import (
	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

type deviceInput struct {
	Token    string `json:"token" binding:"required"`
	Platform string `json:"platform"`
}

// RegisterDevice upserts push token for current user.
func RegisterDevice(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	userID := middleware.UserID(c)
	var in deviceInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	var d models.Device
	if err := config.DB.Where("token = ?", in.Token).First(&d).Error; err == nil {
		d.TenantID = tenantID
		d.UserID = userID
		d.Platform = in.Platform
		config.DB.Save(&d)
		utils.Success(c, d)
		return
	}
	d = models.Device{
		TenantID: tenantID,
		UserID:   userID,
		Token:    in.Token,
		Platform: in.Platform,
	}
	if err := config.DB.Create(&d).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Created(c, d)
}

// TestPush sends a test low stock style push to my devices.
func TestPush(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	tokens := utils.TenantPushTokens(tenantID)
	if len(tokens) == 0 {
		utils.Error(c, 404, "belum ada device terdaftar")
		return
	}
	utils.SendExpoPush(tokens, "StockMate", "Notifikasi aktif, stok menipis akan masuk ke HP ini.", map[string]interface{}{"type": "test"})
	utils.Success(c, gin.H{"sent_to": len(tokens)})
}
