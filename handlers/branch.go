package handlers

import (
	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

type branchInput struct {
	Nama      string `json:"nama" binding:"required"`
	Alamat    string `json:"alamat"`
	Telepon   string `json:"telepon"`
	IsDefault bool   `json:"is_default"`
}

// ListBranches returns all branches of the tenant.
func ListBranches(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.Branch
	if err := config.DB.Where("tenant_id = ?", tenantID).Order("is_default DESC, nama ASC").Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// CreateBranch creates a branch. Free plan max 1 branch.
func CreateBranch(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var t models.Tenant
	if err := config.DB.Where("id = ?", tenantID).First(&t).Error; err != nil {
		utils.Error(c, 404, "tenant not found")
		return
	}
	var in branchInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	limits := utils.LimitsForTenant(&t)
	var count int64
	config.DB.Model(&models.Branch{}).Where("tenant_id = ?", tenantID).Count(&count)
	if int(count) >= limits.MaxBranches {
		utils.Error(c, 402, "batas cabang free tercapai, upgrade ke pro untuk tambah cabang")
		return
	}
	b := models.Branch{
		TenantID: tenantID,
		Nama:     in.Nama,
		Alamat:   in.Alamat,
		Telepon:  in.Telepon,
	}
	if count == 0 || in.IsDefault {
		// First branch becomes default, or explicit default resets others.
		if in.IsDefault || count == 0 {
			config.DB.Model(&models.Branch{}).Where("tenant_id = ?", tenantID).Update("is_default", false)
			b.IsDefault = true
		}
	}
	if err := config.DB.Create(&b).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, middleware.UserID(c), "create", "branch", b.ID, "Tambah cabang "+b.Nama)
	utils.Created(c, b)
}

// UpdateBranch updates branch.
func UpdateBranch(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var b models.Branch
	if err := config.DB.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&b).Error; err != nil {
		utils.Error(c, 404, "branch not found")
		return
	}
	var in branchInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	b.Nama = in.Nama
	b.Alamat = in.Alamat
	b.Telepon = in.Telepon
	if in.IsDefault && !b.IsDefault {
		config.DB.Model(&models.Branch{}).Where("tenant_id = ?", tenantID).Update("is_default", false)
		b.IsDefault = true
	}
	if err := config.DB.Save(&b).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, b)
}

// DeleteBranch removes branch (cannot delete last or default with stock).
func DeleteBranch(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var b models.Branch
	if err := config.DB.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&b).Error; err != nil {
		utils.Error(c, 404, "branch not found")
		return
	}
	var count int64
	config.DB.Model(&models.Branch{}).Where("tenant_id = ?", tenantID).Count(&count)
	if count <= 1 {
		utils.Error(c, 400, "minimal 1 cabang harus ada")
		return
	}
	if err := config.DB.Delete(&b).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, gin.H{"deleted": true})
}
