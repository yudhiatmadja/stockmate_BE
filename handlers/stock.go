package handlers

import (
	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type stockInput struct {
	ProductID string `json:"product_id" binding:"required"`
	Qty       int    `json:"qty" binding:"required,gt=0"`
	Catatan   string `json:"catatan"`
	Note      string `json:"note"`
	BranchID  string `json:"branch_id"`
}

func (in *stockInput) note() string {
	if in.Catatan != "" {
		return in.Catatan
	}
	return in.Note
}

// adjustStock runs inside a DB transaction: locks product row, updates stok, writes movement.
func adjustStock(tx *gorm.DB, tenantID, branchID, productID, tipe string, qty int, catatan, userID string) (*models.Product, error) {
	var p models.Product
	if err := tx.Where("id = ? AND tenant_id = ?", productID, tenantID).First(&p).Error; err != nil {
		return nil, err
	}
	switch tipe {
	case "masuk":
		p.Stok += qty
	case "keluar":
		if p.Stok < qty {
			return nil, gorm.ErrInvalidData
		}
		p.Stok -= qty
	default:
		return nil, gorm.ErrInvalidData
	}
	if err := tx.Save(&p).Error; err != nil {
		return nil, err
	}
	mv := models.StockMovement{
		TenantID:  tenantID,
		BranchID:  branchID,
		ProductID: productID,
		Tipe:      tipe,
		Qty:       qty,
		Catatan:   catatan,
		CreatedBy: userID,
	}
	if err := tx.Create(&mv).Error; err != nil {
		return nil, err
	}
	return &p, nil
}

// StockIn adds stock.
func StockIn(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	userID := middleware.UserID(c)
	var in stockInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	tx := config.DB.Begin()
	p, err := adjustStock(tx, tenantID, in.BranchID, in.ProductID, "masuk", in.Qty, in.note(), userID)
	if err != nil {
		tx.Rollback()
		utils.Error(c, 400, "failed to add stock: "+err.Error())
		return
	}
	if err := tx.Commit().Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, userID, "create", "stock_masuk", p.ID, "Stok masuk "+p.Nama+" +"+utils.Itoa(in.Qty))
	utils.Success(c, p)
}

// StockOut reduces stock.
func StockOut(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	userID := middleware.UserID(c)
	var in stockInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	tx := config.DB.Begin()
	p, err := adjustStock(tx, tenantID, in.BranchID, in.ProductID, "keluar", in.Qty, in.note(), userID)
	if err != nil {
		tx.Rollback()
		utils.Error(c, 400, "insufficient stock or product not found")
		return
	}
	if err := tx.Commit().Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, userID, "create", "stock_keluar", p.ID, "Stok keluar "+p.Nama+" -"+utils.Itoa(in.Qty))
	// Push notif saat stok menipis, hanya untuk trial dan pro.
	if p.Stok <= p.StokMin {
		var t models.Tenant
		if err := config.DB.Where("id = ?", tenantID).First(&t).Error; err == nil {
			if t.IsPro() {
				go utils.NotifyLowStock(tenantID, p.Nama, p.Stok)
			}
		}
	}
	utils.Success(c, p)
}

// ListMovements returns stock movement history.
func ListMovements(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.StockMovement
	q := config.DB.Preload("Product").Where("tenant_id = ?", tenantID).Order("created_at DESC")
	if pid := c.Query("product_id"); pid != "" {
		q = q.Where("product_id = ?", pid)
	}
	if br := c.Query("branch_id"); br != "" {
		q = q.Where("branch_id = ?", br)
	}
	if tipe := c.Query("tipe"); tipe == "masuk" || tipe == "keluar" || tipe == "opname" {
		q = q.Where("tipe = ?", tipe)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

type opnameInput struct {
	ProductID string `json:"product_id" binding:"required"`
	QtyCounted int   `json:"qty_counted" binding:"gte=0"`
	Catatan   string `json:"catatan"`
	Note      string `json:"note"`
	BranchID  string `json:"branch_id"`
}

// StockOpname sets stock to counted qty (stock opname). Records movement tipe opname.
func StockOpname(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	userID := middleware.UserID(c)
	var in opnameInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	catatan := in.Catatan
	if catatan == "" {
		catatan = in.Note
	}
	tx := config.DB.Begin()
	var p models.Product
	if err := tx.Where("id = ? AND tenant_id = ?", in.ProductID, tenantID).First(&p).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 404, "product not found")
		return
	}
	diff := in.QtyCounted - p.Stok
	p.Stok = in.QtyCounted
	if err := tx.Save(&p).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 500, err.Error())
		return
	}
	mv := models.StockMovement{
		TenantID:  tenantID,
		BranchID:  in.BranchID,
		ProductID: p.ID,
		Tipe:      "opname",
		Qty:       diff,
		Catatan:   "Opname: " + catatan,
		CreatedBy: userID,
	}
	if err := tx.Create(&mv).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 500, err.Error())
		return
	}
	if err := tx.Commit().Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, userID, "create", "stock_opname", p.ID, "Opname "+p.Nama+" jadi "+utils.Itoa(in.QtyCounted))
	if p.Stok <= p.StokMin {
		var t models.Tenant
		if err := config.DB.Where("id = ?", tenantID).First(&t).Error; err == nil && t.IsPro() {
			go utils.NotifyLowStock(tenantID, p.Nama, p.Stok)
		}
	}
	utils.Success(c, p)
}
