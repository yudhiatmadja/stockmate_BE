package handlers

import (
	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

type returnItemInput struct {
	ProductID string `json:"product_id" binding:"required"`
	Qty       int    `json:"qty" binding:"required,gt=0"`
}

type returnInput struct {
	Items   []returnItemInput `json:"items" binding:"required,min=1"`
	Alasan  string            `json:"alasan"`
	Reason  string            `json:"reason"`
	BranchID string           `json:"branch_id"`
}

// CreateReturn processes a sales return: restores stock, refunds proportional
// discount share, corrects member earn, and tracks refunded total.
// Poin tukar yang dipakai saat beli tidak dikembalikan (sudah terpakai).
func CreateReturn(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	userID := middleware.UserID(c)
	var in returnInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	alasan := in.Alasan
	if alasan == "" {
		alasan = in.Reason
	}
	tx := config.DB.Begin()
	var trx models.Transaction
	if err := tx.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&trx).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 404, "transaction not found")
		return
	}
	// Already returned qty per product.
	var prev []models.SaleReturn
	tx.Where("transaction_id = ?", trx.ID).Find(&prev)
	returned := map[string]int{}
	for _, r := range prev {
		for _, it := range r.Items {
			returned[it.ProductID] += it.Qty
		}
	}
	orig := map[string]models.TransactionItem{}
	for _, it := range trx.Items {
		orig[it.ProductID] = it
	}
	var items []models.ReturnItem
	var totalRefund int64
	for _, ri := range in.Items {
		oi, ok := orig[ri.ProductID]
		if !ok {
			tx.Rollback()
			utils.Error(c, 400, "product not in transaction: "+ri.ProductID)
			return
		}
		if ri.Qty+returned[ri.ProductID] > oi.Qty {
			tx.Rollback()
			utils.Error(c, 400, "qty retur melebihi qty beli untuk "+oi.Nama)
			return
		}
		var p models.Product
		if err := tx.Where("id = ? AND tenant_id = ?", ri.ProductID, tenantID).First(&p).Error; err != nil {
			tx.Rollback()
			utils.Error(c, 404, "product not found: "+ri.ProductID)
			return
		}
		// Refund per unit: net unit price after proportional transaction discount.
		var allocDisc int64
		if trx.Subtotal > 0 && trx.DiscountRp > 0 {
			allocDisc = trx.DiscountRp * oi.Subtotal / trx.Subtotal
		}
		netLine := oi.Subtotal - allocDisc
		unitRefund := int64(0)
		if oi.Qty > 0 {
			unitRefund = netLine / int64(oi.Qty)
		}
		lineRefund := unitRefund * int64(ri.Qty)
		p.Stok += ri.Qty
		if err := tx.Save(&p).Error; err != nil {
			tx.Rollback()
			utils.Error(c, 500, err.Error())
			return
		}
		mv := models.StockMovement{
			TenantID:  tenantID,
			BranchID:  in.BranchID,
			ProductID: p.ID,
			Tipe:      "masuk",
			Qty:       ri.Qty,
			Catatan:   "Retur penjualan " + trx.Kode,
			CreatedBy: userID,
		}
		if err := tx.Create(&mv).Error; err != nil {
			tx.Rollback()
			utils.Error(c, 500, err.Error())
			return
		}
		items = append(items, models.ReturnItem{ProductID: p.ID, Nama: p.Nama, Qty: ri.Qty, Refund: lineRefund})
		totalRefund += lineRefund
	}
	// Correct member earn for refunded amount.
	pointsBack := 0
	if trx.MemberID != "" && totalRefund > 0 && config.App.PointsEarnPer > 0 {
		pointsBack = int(totalRefund / config.App.PointsEarnPer)
		var m models.Member
		if err := tx.Where("id = ?", trx.MemberID).First(&m).Error; err == nil {
			m.Poin -= pointsBack
			if m.Poin < 0 {
				pointsBack += m.Poin
				if pointsBack < 0 {
					pointsBack = 0
				}
				m.Poin = 0
			}
			m.TotalBelanja -= totalRefund
			if m.TotalBelanja < 0 {
				m.TotalBelanja = 0
			}
			tx.Save(&m)
		}
	}
	trx.RefundedRp += totalRefund
	if err := tx.Save(&trx).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 500, err.Error())
		return
	}
	ret := models.SaleReturn{
		TenantID:        tenantID,
		TransactionID:   trx.ID,
		BranchID:        in.BranchID,
		MemberID:        trx.MemberID,
		Items:           items,
		TotalRefund:     totalRefund,
		PointsDikoreksi: pointsBack,
		Alasan:          alasan,
		CreatedBy:       userID,
	}
	if err := tx.Create(&ret).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 500, err.Error())
		return
	}
	if err := tx.Commit().Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, userID, "create", "return", ret.ID, "Retur "+trx.Kode+" refund Rp"+utils.Itoa(int(totalRefund)))
	utils.Created(c, gin.H{"return": ret, "transaction": trx})
}

// ListReturns lists returns of the tenant.
func ListReturns(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.SaleReturn
	q := config.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC")
	if tid := c.Query("transaction_id"); tid != "" {
		q = q.Where("transaction_id = ?", tid)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// TransactionReturns lists returns of one transaction.
func TransactionReturns(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.SaleReturn
	if err := config.DB.Where("tenant_id = ? AND transaction_id = ?", tenantID, c.Param("id")).Order("created_at DESC").Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}
