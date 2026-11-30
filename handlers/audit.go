package handlers

import (
	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

// logAudit records an activity. Failures are ignored so main flow never breaks.
func logAudit(tenantID, userID, aksi, entitas, entitasID, detail string) {
	if tenantID == "" {
		return
	}
	var userName string
	if userID != "" {
		var u models.User
		if err := config.DB.Where("id = ?", userID).First(&u).Error; err == nil {
			userName = u.Name
		}
	}
	_ = config.DB.Create(&models.AuditLog{
		TenantID:  tenantID,
		UserID:    userID,
		UserName:  userName,
		Aksi:      aksi,
		Entitas:   entitas,
		EntitasID: entitasID,
		Detail:    detail,
	}).Error
}

// ListAuditLogs returns activity history of the tenant (owner and staff).
func ListAuditLogs(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.AuditLog
	q := config.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC")
	if e := c.Query("entitas"); e != "" {
		q = q.Where("entitas = ?", e)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// AdminListAuditLogs lists audit logs across tenants with optional tenant filter.
func AdminListAuditLogs(c *gin.Context) {
	var items []models.AuditLog
	q := config.DB.Order("created_at DESC")
	if tid := c.Query("tenant_id"); tid != "" {
		q = q.Where("tenant_id = ?", tid)
	}
	if e := c.Query("entitas"); e != "" {
		q = q.Where("entitas = ?", e)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}
