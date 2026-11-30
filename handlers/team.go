package handlers

import (
	"strings"

	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type inviteInput struct {
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// ListTeam returns owner plus staff of the tenant.
func ListTeam(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var users []models.User
	if err := config.DB.Where("tenant_id = ?", tenantID).Order("created_at ASC").Find(&users).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, users)
}

// InviteStaff creates a staff kasir account under the same tenant.
// Only owner can invite. Free plan max 1 staff, Pro unlimited.
func InviteStaff(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var in inviteInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	email := strings.ToLower(strings.TrimSpace(in.Email))
	var existing models.User
	if err := config.DB.Where("email = ?", email).First(&existing).Error; err == nil {
		utils.Error(c, 409, "email already registered")
		return
	}
	var t models.Tenant
	if err := config.DB.Where("id = ?", tenantID).First(&t).Error; err != nil {
		utils.Error(c, 404, "tenant not found")
		return
	}
	if !t.IsPro() {
		var count int64
		config.DB.Model(&models.User{}).Where("tenant_id = ? AND role = ?", tenantID, "staff").Count(&count)
		if count >= 1 {
			utils.Error(c, 402, "free max 1 staff, upgrade ke pro untuk staff tanpa batas")
			return
		}
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.Error(c, 500, "failed to hash password")
		return
	}
	u := models.User{
		TenantID: &tenantID,
		Name:     in.Name,
		Email:    email,
		Password: string(hash),
		Role:     "staff",
	}
	if err := config.DB.Create(&u).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Created(c, u)
}

type updateStaffInput struct {
	Name string `json:"name"`
	Role string `json:"role"`
}

// UpdateStaff updates staff name or promotes to owner (owner only).
func UpdateStaff(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var u models.User
	if err := config.DB.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&u).Error; err != nil {
		utils.Error(c, 404, "user not found")
		return
	}
	if u.Role == "admin_app" {
		utils.Error(c, 403, "cannot edit admin")
		return
	}
	var in updateStaffInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	if in.Name != "" {
		u.Name = in.Name
	}
	if in.Role == "staff" || in.Role == "owner" {
		// Prevent removing the last owner.
		if u.Role == "owner" && in.Role == "staff" {
			var ownerCount int64
			config.DB.Model(&models.User{}).Where("tenant_id = ? AND role = ?", tenantID, "owner").Count(&ownerCount)
			if ownerCount <= 1 {
				utils.Error(c, 400, "minimal 1 owner harus ada")
				return
			}
		}
		u.Role = in.Role
	}
	if err := config.DB.Save(&u).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, u)
}

// RemoveStaff deletes a staff account (owner only, cannot delete self owner tunggal).
func RemoveStaff(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	requester := middleware.UserID(c)
	id := c.Param("id")
	if id == requester {
		utils.Error(c, 400, "tidak bisa hapus akun sendiri")
		return
	}
	var u models.User
	if err := config.DB.Where("id = ? AND tenant_id = ?", id, tenantID).First(&u).Error; err != nil {
		utils.Error(c, 404, "user not found")
		return
	}
	if u.Role == "owner" {
		var ownerCount int64
		config.DB.Model(&models.User{}).Where("tenant_id = ? AND role = ?", tenantID, "owner").Count(&ownerCount)
		if ownerCount <= 1 {
			utils.Error(c, 400, "minimal 1 owner harus ada")
			return
		}
	}
	if err := config.DB.Delete(&u).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, gin.H{"deleted": true})
}
