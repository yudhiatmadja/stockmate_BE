package handlers

import (
	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

type feedbackInput struct {
	Kategori string `json:"kategori"`
	Category string `json:"category"`
	Pesan    string `json:"pesan"`
	Message  string `json:"message"`
}

// CreateFeedback lets a tenant submit bug/feature report.
func CreateFeedback(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	userID := middleware.UserID(c)
	var in feedbackInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	kategori := in.Kategori
	if kategori == "" {
		kategori = in.Category
	}
	pesan := in.Pesan
	if pesan == "" {
		pesan = in.Message
	}
	// Alias English category names to Indonesian enum.
	if kategori == "saran" || kategori == "feature" || kategori == "fitur_request" {
		kategori = "fitur"
	}
	if kategori == "error" || kategori == "issue" {
		kategori = "bug"
	}
	if kategori == "other" {
		kategori = "lainnya"
	}
	if kategori != "bug" && kategori != "fitur" && kategori != "lainnya" {
		utils.Error(c, 400, "kategori must be bug, fitur, or lainnya")
		return
	}
	if pesan == "" {
		utils.Error(c, 400, "pesan wajib diisi")
		return
	}
	fb := models.Feedback{
		TenantID: tenantID,
		UserID:   userID,
		Kategori: kategori,
		Pesan:    pesan,
		Status:   "open",
	}
	if err := config.DB.Create(&fb).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Created(c, fb)
}

// ListMyFeedback lists feedback of the current tenant.
func ListMyFeedback(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.Feedback
	if err := config.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// AdminListFeedback lists all feedback (admin_app).
func AdminListFeedback(c *gin.Context) {
	var items []models.Feedback
	q := config.DB.Order("created_at DESC")
	if s := c.Query("status"); s != "" {
		q = q.Where("status = ?", s)
	}
	if k := c.Query("kategori"); k != "" {
		q = q.Where("kategori = ?", k)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

type feedbackStatusInput struct {
	Status string `json:"status" binding:"required"`
}

// AdminUpdateFeedback updates feedback status (admin_app).
func AdminUpdateFeedback(c *gin.Context) {
	var in feedbackStatusInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	if in.Status != "open" && in.Status != "progress" && in.Status != "done" {
		utils.Error(c, 400, "status must be open, progress, or done")
		return
	}
	var fb models.Feedback
	if err := config.DB.Where("id = ?", c.Param("id")).First(&fb).Error; err != nil {
		utils.Error(c, 404, "feedback not found")
		return
	}
	fb.Status = in.Status
	if err := config.DB.Save(&fb).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, fb)
}
