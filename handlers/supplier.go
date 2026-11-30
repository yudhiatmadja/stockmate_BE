package handlers

import (
	"time"

	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

type supplierInput struct {
	Nama    string `json:"nama"`
	Name    string `json:"name"`
	Kontak  string `json:"kontak"`
	Phone   string `json:"phone"`
	Contact string `json:"contact"`
	Alamat  string `json:"alamat"`
	Address string `json:"address"`
}

func (in *supplierInput) normalize() (nama, kontak, alamat string) {
	nama = in.Nama
	if nama == "" {
		nama = in.Name
	}
	kontak = in.Kontak
	if kontak == "" {
		kontak = in.Phone
	}
	if kontak == "" {
		kontak = in.Contact
	}
	alamat = in.Alamat
	if alamat == "" {
		alamat = in.Address
	}
	return
}

type purchaseInput struct {
	ProductID string `json:"product_id" binding:"required"`
	Qty       int    `json:"qty" binding:"required,gt=0"`
	HargaBeli int64  `json:"harga_beli" binding:"required,gte=0"`
	BranchID  string `json:"branch_id"`
}

// ListSuppliers lists tenant suppliers.
func ListSuppliers(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.Supplier
	if err := config.DB.Where("tenant_id = ?", tenantID).Order("nama ASC").Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// CreateSupplier creates a supplier.
func CreateSupplier(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var in supplierInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	nama, kontak, alamat := in.normalize()
	if nama == "" {
		utils.Error(c, 400, "nama supplier wajib diisi")
		return
	}
	s := models.Supplier{TenantID: tenantID, Nama: nama, Kontak: kontak, Alamat: alamat}
	if err := config.DB.Create(&s).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, middleware.UserID(c), "create", "supplier", s.ID, "Tambah supplier "+s.Nama)
	utils.Created(c, s)
}

// GetSupplier detail.
func GetSupplier(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var s models.Supplier
	if err := config.DB.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&s).Error; err != nil {
		utils.Error(c, 404, "supplier not found")
		return
	}
	utils.Success(c, s)
}

// UpdateSupplier updates a supplier.
func UpdateSupplier(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var s models.Supplier
	if err := config.DB.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&s).Error; err != nil {
		utils.Error(c, 404, "supplier not found")
		return
	}
	var in supplierInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	nama, kontak, alamat := in.normalize()
	if nama == "" {
		utils.Error(c, 400, "nama supplier wajib diisi")
		return
	}
	s.Nama = nama
	s.Kontak = kontak
	s.Alamat = alamat
	if err := config.DB.Save(&s).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, middleware.UserID(c), "update", "supplier", s.ID, "Ubah supplier "+s.Nama)
	utils.Success(c, s)
}

// DeleteSupplier removes a supplier.
func DeleteSupplier(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	if err := config.DB.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).Delete(&models.Supplier{}).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, gin.H{"deleted": true})
}

// CreatePurchase records a purchase from a supplier and increases stock transactionally.
func CreatePurchase(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	userID := middleware.UserID(c)
	supplierID := c.Param("id")
	var sup models.Supplier
	if err := config.DB.Where("id = ? AND tenant_id = ?", supplierID, tenantID).First(&sup).Error; err != nil {
		utils.Error(c, 404, "supplier not found")
		return
	}
	var in purchaseInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	tx := config.DB.Begin()
	var p models.Product
	if err := tx.Where("id = ? AND tenant_id = ?", in.ProductID, tenantID).First(&p).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 404, "product not found")
		return
	}
	p.Stok += in.Qty
	if in.HargaBeli > 0 {
		p.HargaBeli = in.HargaBeli
	}
	if err := tx.Save(&p).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 500, err.Error())
		return
	}
	pur := models.Purchase{
		TenantID:   tenantID,
		BranchID:   in.BranchID,
		SupplierID: supplierID,
		ProductID:  in.ProductID,
		Qty:        in.Qty,
		HargaBeli:  in.HargaBeli,
		Tanggal:    time.Now(),
	}
	if err := tx.Create(&pur).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 500, err.Error())
		return
	}
	mv := models.StockMovement{
		TenantID:  tenantID,
		BranchID:  in.BranchID,
		ProductID: in.ProductID,
		Tipe:      "masuk",
		Qty:       in.Qty,
		Catatan:   "Pembelian dari supplier " + sup.Nama,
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
	logAudit(tenantID, userID, "create", "purchase", pur.ID, "Beli dari supplier "+sup.Nama)
	utils.Created(c, pur)
}

// SupplierPurchases lists purchase history for one supplier (riwayat supplier).
func SupplierPurchases(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	supplierID := c.Param("id")
	var items []models.Purchase
	if err := config.DB.Preload("Product").Preload("Supplier").
		Where("tenant_id = ? AND supplier_id = ?", tenantID, supplierID).
		Order("tanggal DESC").Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// ListPurchases lists all purchase history of the tenant.
func ListPurchases(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.Purchase
	q := config.DB.Preload("Product").Preload("Supplier").Where("tenant_id = ?", tenantID).Order("tanggal DESC")
	if pid := c.Query("product_id"); pid != "" {
		q = q.Where("product_id = ?", pid)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}
