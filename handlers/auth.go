package handlers

import (
	"strings"
	"time"

	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type registerInput struct {
	NamaToko string `json:"nama_toko" binding:"required"`
	Alamat   string `json:"alamat"`
	Telepon  string `json:"telepon"`
	Name     string `json:"name" binding:"required"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

type loginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

// Register creates a new tenant plus its owner user.
func Register(c *gin.Context) {
	var in registerInput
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
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		utils.Error(c, 500, "failed to hash password")
		return
	}

	tx := config.DB.Begin()
	tenant := models.Tenant{
		NamaToko:           in.NamaToko,
		Alamat:             in.Alamat,
		Telepon:            in.Telepon,
		Plan:               "trial",
		SubscriptionStatus: "trial",
	}
	if err := tx.Create(&tenant).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 500, err.Error())
		return
	}
	user := models.User{
		TenantID: &tenant.ID,
		Name:     in.Name,
		Email:    email,
		Password: string(hash),
		Role:     "owner",
	}
	if err := tx.Create(&user).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 500, err.Error())
		return
	}
	exp := time.Now().Add(time.Duration(config.App.TrialDays) * 24 * time.Hour)
	tenant.OwnerID = user.ID
	tenant.ExpiredAt = &exp
	tenant.TrialEndsAt = &exp
	if err := tx.Save(&tenant).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 500, err.Error())
		return
	}
	// Default branch for new tenant (Pusat).
	_ = tx.Create(&models.Branch{
		TenantID:  tenant.ID,
		Nama:      "Pusat",
		Alamat:    in.Alamat,
		Telepon:   in.Telepon,
		IsDefault: true,
	}).Error
	if err := tx.Commit().Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}

	token, err := utils.Generate(user.ID, tenant.ID, user.Role)
	if err != nil {
		utils.Error(c, 500, "failed to generate token")
		return
	}
	utils.Created(c, gin.H{"token": token, "user": user, "tenant": tenant})
}

// Login authenticates by email + password.
func Login(c *gin.Context) {
	var in loginInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	var user models.User
	if err := config.DB.Where("email = ?", strings.ToLower(strings.TrimSpace(in.Email))).First(&user).Error; err != nil {
		utils.Error(c, 401, "invalid email or password")
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(in.Password)); err != nil {
		utils.Error(c, 401, "invalid email or password")
		return
	}
	tenantID := ""
	if user.TenantID != nil {
		tenantID = *user.TenantID
	}
	token, err := utils.Generate(user.ID, tenantID, user.Role)
	if err != nil {
		utils.Error(c, 500, "failed to generate token")
		return
	}
	var tenant *models.Tenant
	if tenantID != "" {
		var t models.Tenant
		if err := config.DB.Where("id = ?", tenantID).First(&t).Error; err == nil {
			tenant = &t
		}
	}
	utils.Success(c, gin.H{"token": token, "user": user, "tenant": tenant})
}

// Me returns current user + tenant.
func Me(c *gin.Context) {
	uid := middleware.UserID(c)
	var user models.User
	if err := config.DB.Preload("Tenant").Where("id = ?", uid).First(&user).Error; err != nil {
		utils.Error(c, 404, "user not found")
		return
	}
	utils.Success(c, user)
}
