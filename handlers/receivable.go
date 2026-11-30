package handlers

import (
	"time"

	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

type payInput struct {
	Amount  int64  `json:"amount" binding:"required,gt=0"`
	Catatan string `json:"catatan"`
	Note    string `json:"note"`
}

// ListReceivables lists debts with optional status and member filter.
func ListReceivables(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.Receivable
	q := config.DB.Preload("Member").Where("tenant_id = ?", tenantID).Order("created_at DESC")
	if s := c.Query("status"); s == "open" || s == "partial" || s == "paid" {
		q = q.Where("status = ?", s)
	}
	if m := c.Query("member_id"); m != "" {
		q = q.Where("member_id = ?", m)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// GetReceivable detail with payments.
func GetReceivable(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var r models.Receivable
	if err := config.DB.Preload("Member").Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&r).Error; err != nil {
		utils.Error(c, 404, "piutang not found")
		return
	}
	var pays []models.ReceivablePayment
	config.DB.Where("receivable_id = ?", r.ID).Order("created_at ASC").Find(&pays)
	utils.Success(c, gin.H{"receivable": r, "payments": pays})
}

// PayReceivable records an installment.
func PayReceivable(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	userID := middleware.UserID(c)
	var in payInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	tx := config.DB.Begin()
	var r models.Receivable
	if err := tx.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&r).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 404, "piutang not found")
		return
	}
	if r.Status == "paid" {
		tx.Rollback()
		utils.Error(c, 400, "piutang sudah lunas")
		return
	}
	if in.Amount > r.Sisa {
		tx.Rollback()
		utils.Error(c, 400, "bayar melebihi sisa")
		return
	}
	r.Dibayar += in.Amount
	r.Sisa -= in.Amount
	if r.Sisa <= 0 {
		r.Sisa = 0
		r.Status = "paid"
	} else if r.Dibayar > 0 {
		r.Status = "partial"
	}
	if err := tx.Save(&r).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 500, err.Error())
		return
	}
	pay := models.ReceivablePayment{
		ReceivableID: r.ID,
		TenantID:     tenantID,
		Amount:       in.Amount,
		CreatedBy:    userID,
	}
	if err := tx.Create(&pay).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 500, err.Error())
		return
	}
	if err := tx.Commit().Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	note := in.Catatan
	if note == "" {
		note = in.Note
	}
	logAudit(tenantID, userID, "create", "receivable_pay", pay.ID, "Bayar piutang Rp"+utils.Itoa(int(in.Amount))+" "+note)
	utils.Created(c, gin.H{"receivable": r, "payment": pay})
}

// ReceivableSummary returns open count and total outstanding.
func ReceivableSummary(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var openCount int64
	config.DB.Model(&models.Receivable{}).Where("tenant_id = ? AND status != ?", tenantID, "paid").Count(&openCount)
	type sum struct {
		Sisa int64
	}
	var s sum
	config.DB.Model(&models.Receivable{}).Where("tenant_id = ? AND status != ?", tenantID, "paid").Select("COALESCE(SUM(sisa),0) as sisa").Scan(&s)
	var overdue int64
	now := time.Now()
	config.DB.Model(&models.Receivable{}).Where("tenant_id = ? AND status != ? AND jatuh_tempo IS NOT NULL AND jatuh_tempo < ?", tenantID, "paid", now).Count(&overdue)
	utils.Success(c, gin.H{"terbuka": openCount, "sisa_rp": s.Sisa, "lewat_tempo": overdue})
}
