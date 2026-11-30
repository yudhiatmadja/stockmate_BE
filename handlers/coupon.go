package handlers

import (
	"strconv"
	"strings"
	"time"

	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

type couponInput struct {
	Kode       string `json:"kode"`
	Nama       string `json:"nama"`
	Tipe       string `json:"tipe"`
	Nilai      int64  `json:"nilai"`
	MinBelanja int64  `json:"min_belanja"`
	MaxDiskon  int64  `json:"max_diskon"`
	Mulai      string `json:"mulai"`
	Selesai    string `json:"selesai"`
	Kuota      int    `json:"kuota"`
	Aktif      *bool  `json:"aktif"`
}

// ListCoupons lists tenant coupons.
func ListCoupons(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.Coupon
	q := config.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC")
	if c.Query("aktif") == "true" {
		q = q.Where("aktif = ?", true)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// CreateCoupon creates a scheduled coupon. Kode unique per tenant.
func CreateCoupon(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var in couponInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	kode := strings.ToUpper(strings.TrimSpace(in.Kode))
	if kode == "" {
		utils.Error(c, 400, "kode kupon wajib diisi")
		return
	}
	if in.Tipe != "" && in.Tipe != "percent" && in.Tipe != "rp" {
		utils.Error(c, 400, "tipe harus percent atau rp")
		return
	}
	tipe := in.Tipe
	if tipe == "" {
		tipe = "rp"
	}
	if in.Nilai <= 0 {
		utils.Error(c, 400, "nilai kupon wajib lebih dari 0")
		return
	}
	var dup models.Coupon
	if err := config.DB.Where("tenant_id = ? AND kode = ?", tenantID, kode).First(&dup).Error; err == nil {
		utils.Error(c, 409, "kode kupon sudah dipakai")
		return
	}
	cp := models.Coupon{
		TenantID:   tenantID,
		Kode:       kode,
		Nama:       in.Nama,
		Tipe:       tipe,
		Nilai:      in.Nilai,
		MinBelanja: in.MinBelanja,
		MaxDiskon:  in.MaxDiskon,
		Kuota:      in.Kuota,
		Aktif:      true,
	}
	if in.Aktif != nil {
		cp.Aktif = *in.Aktif
	}
	if in.Mulai != "" {
		if t, err := time.Parse("2006-01-02", in.Mulai); err == nil {
			cp.Mulai = &t
		}
	}
	if in.Selesai != "" {
		if t, err := time.Parse("2006-01-02", in.Selesai); err == nil {
			end := t.Add(23*time.Hour + 59*time.Minute)
			cp.Selesai = &end
		}
	}
	if err := config.DB.Create(&cp).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, middleware.UserID(c), "create", "coupon", cp.ID, "Buat kupon "+cp.Kode)
	utils.Created(c, cp)
}

// UpdateCoupon updates schedule, quota, or active flag.
func UpdateCoupon(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var cp models.Coupon
	if err := config.DB.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&cp).Error; err != nil {
		utils.Error(c, 404, "coupon not found")
		return
	}
	var in couponInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	if in.Nama != "" {
		cp.Nama = in.Nama
	}
	if in.Tipe == "percent" || in.Tipe == "rp" {
		cp.Tipe = in.Tipe
	}
	if in.Nilai > 0 {
		cp.Nilai = in.Nilai
	}
	cp.MinBelanja = in.MinBelanja
	cp.MaxDiskon = in.MaxDiskon
	if in.Kuota >= 0 {
		cp.Kuota = in.Kuota
	}
	if in.Aktif != nil {
		cp.Aktif = *in.Aktif
	}
	if in.Mulai != "" {
		if t, err := time.Parse("2006-01-02", in.Mulai); err == nil {
			cp.Mulai = &t
		}
	}
	if in.Selesai != "" {
		if t, err := time.Parse("2006-01-02", in.Selesai); err == nil {
			end := t.Add(23*time.Hour + 59*time.Minute)
			cp.Selesai = &end
		}
	}
	if err := config.DB.Save(&cp).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, middleware.UserID(c), "update", "coupon", cp.ID, "Ubah kupon "+cp.Kode)
	utils.Success(c, cp)
}

// DeleteCoupon removes a coupon.
func DeleteCoupon(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var cp models.Coupon
	if err := config.DB.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&cp).Error; err != nil {
		utils.Error(c, 404, "coupon not found")
		return
	}
	if err := config.DB.Delete(&cp).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, middleware.UserID(c), "delete", "coupon", cp.ID, "Hapus kupon "+cp.Kode)
	utils.Success(c, gin.H{"deleted": true})
}

// ValidateCoupon checks a code against a spend amount without applying it.
func ValidateCoupon(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	kode := strings.ToUpper(strings.TrimSpace(c.Query("kode")))
	var amount int64
	if a := c.Query("amount"); a != "" {
		if v, err := strconv.ParseInt(a, 10, 64); err == nil && v >= 0 {
			amount = v
		}
	}
	var cp models.Coupon
	if err := config.DB.Where("tenant_id = ? AND kode = ?", tenantID, kode).First(&cp).Error; err != nil {
		utils.Error(c, 404, "kupon tidak ditemukan")
		return
	}
	disc, msg := cp.Validate(amount)
	if msg != "" {
		utils.Error(c, 400, msg)
		return
	}
	utils.Success(c, gin.H{"coupon": cp, "discount": disc})
}
