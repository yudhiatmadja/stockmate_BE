package handlers

import (
	"regexp"

	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

type tenantUpdateInput struct {
	NamaToko    string `json:"nama_toko"`
	Alamat      string `json:"alamat"`
	Telepon     string `json:"telepon"`
	WarnaAksen  string `json:"warna_aksen"`
	DigestEmail *bool  `json:"digest_email"`
}

// GetMyTenant returns the current tenant profile.
func GetMyTenant(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var t models.Tenant
	if err := config.DB.Where("id = ?", tenantID).First(&t).Error; err != nil {
		utils.Error(c, 404, "tenant not found")
		return
	}
	utils.Success(c, t)
}

// UpdateMyTenant updates store profile including accent color. Owner only.
func UpdateMyTenant(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var t models.Tenant
	if err := config.DB.Where("id = ?", tenantID).First(&t).Error; err != nil {
		utils.Error(c, 404, "tenant not found")
		return
	}
	var in tenantUpdateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	if in.NamaToko != "" {
		t.NamaToko = in.NamaToko
	}
	if in.Alamat != "" {
		t.Alamat = in.Alamat
	}
	if in.Telepon != "" {
		t.Telepon = in.Telepon
	}
	if in.WarnaAksen != "" {
		if !hexColor.MatchString(in.WarnaAksen) {
			utils.Error(c, 400, "warna aksen harus format hex seperti #1976d2")
			return
		}
		t.WarnaAksen = in.WarnaAksen
	}
	if in.DigestEmail != nil {
		t.DigestEmail = *in.DigestEmail
	}
	if err := config.DB.Save(&t).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, middleware.UserID(c), "update", "tenant", t.ID, "Ubah profil toko "+t.NamaToko)
	utils.Success(c, t)
}
