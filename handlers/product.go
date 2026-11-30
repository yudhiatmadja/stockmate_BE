package handlers

import (
	"time"

	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

type productInput struct {
	Nama      string `json:"nama"`
	Name      string `json:"name"`
	SKU       string `json:"sku"`
	Barcode   string `json:"barcode"`
	Kategori  string `json:"kategori"`
	Category  string `json:"category"`
	HargaBeli int64  `json:"harga_beli"`
	BuyPrice  int64  `json:"buy_price"`
	HargaJual int64  `json:"harga_jual"`
	SellPrice int64  `json:"sell_price"`
	Stok      *int   `json:"stok"`
	Stock     *int   `json:"stock"`
	StokMin   *int   `json:"stok_min"`
	MinStock  *int   `json:"min_stock"`
	BranchID  string `json:"branch_id"`
	// Multi harga and promo (dual names accepted).
	HargaGrosir    int64  `json:"harga_grosir"`
	WholesalePrice int64  `json:"wholesale_price"`
	MinGrosir      int    `json:"min_grosir"`
	MinWholesale   int    `json:"min_wholesale"`
	PromoHarga     int64  `json:"promo_harga"`
	PromoPrice     int64  `json:"promo_price"`
	PromoMulai     string `json:"promo_mulai"`
	PromoStart     string `json:"promo_start"`
	PromoSampai    string `json:"promo_sampai"`
	PromoEnd       string `json:"promo_end"`
	IsFavorit      *bool  `json:"is_favorit"`
	IsFavorite     *bool  `json:"is_favorite"`
}

// normalize merges Indonesian and English field names (mobile sends both styles).
func (in *productInput) normalize() (nama string, hargaBeli, hargaJual int64, stok, stokMin int, kategori string) {
	nama = in.Nama
	if nama == "" {
		nama = in.Name
	}
	hargaBeli = in.HargaBeli
	if hargaBeli == 0 {
		hargaBeli = in.BuyPrice
	}
	hargaJual = in.HargaJual
	if hargaJual == 0 {
		hargaJual = in.SellPrice
	}
	if in.Stok != nil {
		stok = *in.Stok
	} else if in.Stock != nil {
		stok = *in.Stock
	}
	if in.StokMin != nil {
		stokMin = *in.StokMin
	} else if in.MinStock != nil {
		stokMin = *in.MinStock
	} else {
		stokMin = 5
	}
	kategori = in.Kategori
	if kategori == "" {
		kategori = in.Category
	}
	return
}

// parseDate accepts YYYY-MM-DD and returns nil when empty or invalid.
func parsePromoDate(s string) *time.Time {
	if s == "" {
		return nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil
	}
	return &t
}

// applyPricing copies multi harga and promo fields from input to product.
func (in *productInput) applyPricing(p *models.Product) {
	if in.HargaGrosir != 0 {
		p.HargaGrosir = in.HargaGrosir
	} else if in.WholesalePrice != 0 {
		p.HargaGrosir = in.WholesalePrice
	}
	if in.MinGrosir != 0 {
		p.MinGrosir = in.MinGrosir
	} else if in.MinWholesale != 0 {
		p.MinGrosir = in.MinWholesale
	}
	if in.PromoHarga != 0 {
		p.PromoHarga = in.PromoHarga
	} else if in.PromoPrice != 0 {
		p.PromoHarga = in.PromoPrice
	}
	mulai := in.PromoMulai
	if mulai == "" {
		mulai = in.PromoStart
	}
	if mulai != "" {
		p.PromoMulai = parsePromoDate(mulai)
	}
	sampai := in.PromoSampai
	if sampai == "" {
		sampai = in.PromoEnd
	}
	if sampai != "" {
		t := parsePromoDate(sampai)
		if t != nil {
			// Promo berlaku sampai akhir hari.
			end := t.Add(23*time.Hour + 59*time.Minute)
			p.PromoSampai = &end
		} else {
			p.PromoSampai = nil
		}
	}
}

// ListProducts returns all products of the tenant.
func ListProducts(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.Product
	q := config.DB.Where("tenant_id = ?", tenantID)
	if cat := c.Query("kategori"); cat != "" {
		q = q.Where("kategori = ?", cat)
	}
	if fav := c.Query("favorit"); fav == "true" || fav == "1" {
		q = q.Where("is_favorit = ?", true)
	}
	if br := c.Query("branch_id"); br != "" {
		q = q.Where("branch_id = ?", br)
	}
	if search := c.Query("search"); search != "" {
		like := "%" + search + "%"
		q = q.Where("nama LIKE ? OR sku LIKE ? OR barcode LIKE ?", like, like, like)
	}
	if err := q.Order("nama ASC").Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// LowStock returns products where stok <= stok_min.
func LowStock(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.Product
	if err := config.DB.Where("tenant_id = ? AND stok <= stok_min", tenantID).Order("stok ASC").Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// GetByBarcode finds a product by barcode (scanner support).
func GetByBarcode(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	barcode := c.Param("barcode")
	var p models.Product
	if err := config.DB.Where("tenant_id = ? AND barcode = ?", tenantID, barcode).First(&p).Error; err != nil {
		utils.Error(c, 404, "product not found")
		return
	}
	utils.Success(c, p)
}

// GetProduct detail.
func GetProduct(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var p models.Product
	if err := config.DB.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&p).Error; err != nil {
		utils.Error(c, 404, "product not found")
		return
	}
	utils.Success(c, p)
}

// CreateProduct creates a product for the tenant.
func CreateProduct(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var t models.Tenant
	if err := config.DB.Where("id = ?", tenantID).First(&t).Error; err == nil {
		limits := utils.LimitsForTenant(&t)
		var count int64
		config.DB.Model(&models.Product{}).Where("tenant_id = ?", tenantID).Count(&count)
		if int(count) >= limits.MaxProducts {
			utils.Error(c, 402, "batas produk free tercapai, upgrade ke pro untuk tambah produk")
			return
		}
	}
	var in productInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	nama, hargaBeli, hargaJual, stok, stokMin, kategori := in.normalize()
	if nama == "" {
		utils.Error(c, 400, "nama produk wajib diisi")
		return
	}
	if hargaJual <= 0 {
		utils.Error(c, 400, "harga jual wajib lebih dari 0")
		return
	}
	if in.Barcode != "" {
		var dup models.Product
		if err := config.DB.Where("tenant_id = ? AND barcode = ?", tenantID, in.Barcode).First(&dup).Error; err == nil {
			utils.Error(c, 409, "barcode already exists")
			return
		}
	}
	if in.SKU != "" {
		var dup models.Product
		if err := config.DB.Where("tenant_id = ? AND sku = ?", tenantID, in.SKU).First(&dup).Error; err == nil {
			utils.Error(c, 409, "sku already exists")
			return
		}
	}
	p := models.Product{
		TenantID:  tenantID,
		BranchID:  in.BranchID,
		Nama:      nama,
		SKU:       in.SKU,
		Barcode:   in.Barcode,
		Kategori:  kategori,
		HargaBeli: hargaBeli,
		HargaJual: hargaJual,
		Stok:      stok,
		StokMin:   stokMin,
	}
	in.applyPricing(&p)
	if in.IsFavorit != nil {
		p.IsFavorit = *in.IsFavorit
	} else if in.IsFavorite != nil {
		p.IsFavorit = *in.IsFavorite
	}
	if err := config.DB.Create(&p).Error; err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	logAudit(tenantID, middleware.UserID(c), "create", "product", p.ID, "Tambah produk "+p.Nama)
	utils.Created(c, p)
}

// UpdateProduct updates a product.
func UpdateProduct(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var p models.Product
	if err := config.DB.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&p).Error; err != nil {
		utils.Error(c, 404, "product not found")
		return
	}
	var in productInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	if in.Barcode != "" && in.Barcode != p.Barcode {
		var dup models.Product
		if err := config.DB.Where("tenant_id = ? AND barcode = ?", tenantID, in.Barcode).First(&dup).Error; err == nil {
			utils.Error(c, 409, "barcode already exists")
			return
		}
	}
	if in.SKU != "" && in.SKU != p.SKU {
		var dup models.Product
		if err := config.DB.Where("tenant_id = ? AND sku = ?", tenantID, in.SKU).First(&dup).Error; err == nil {
			utils.Error(c, 409, "sku already exists")
			return
		}
	}
	nama, hargaBeli, hargaJual, _, stokMin, kategori := in.normalize()
	if nama == "" {
		utils.Error(c, 400, "nama produk wajib diisi")
		return
	}
	if hargaJual <= 0 {
		utils.Error(c, 400, "harga jual wajib lebih dari 0")
		return
	}
	p.Nama = nama
	p.SKU = in.SKU
	p.Barcode = in.Barcode
	p.Kategori = kategori
	p.HargaBeli = hargaBeli
	p.HargaJual = hargaJual
	p.StokMin = stokMin
	if in.BranchID != "" {
		p.BranchID = in.BranchID
	}
	in.applyPricing(&p)
	if in.IsFavorit != nil {
		p.IsFavorit = *in.IsFavorit
	} else if in.IsFavorite != nil {
		p.IsFavorit = *in.IsFavorite
	}
	// Stok only changed via stock movements; ignore in.Stok here to keep consistency.
	if err := config.DB.Save(&p).Error; err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	logAudit(tenantID, middleware.UserID(c), "update", "product", p.ID, "Ubah produk "+p.Nama)
	utils.Success(c, p)
}

// ToggleFavorite flips the fast cashier favorite flag.
func ToggleFavorite(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var p models.Product
	if err := config.DB.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&p).Error; err != nil {
		utils.Error(c, 404, "product not found")
		return
	}
	p.IsFavorit = !p.IsFavorit
	if err := config.DB.Save(&p).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, p)
}

// DeleteProduct removes a product.
func DeleteProduct(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var p models.Product
	if err := config.DB.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&p).Error; err != nil {
		utils.Error(c, 404, "product not found")
		return
	}
	if err := config.DB.Delete(&p).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, middleware.UserID(c), "delete", "product", p.ID, "Hapus produk "+p.Nama)
	utils.Success(c, gin.H{"deleted": true})
}
