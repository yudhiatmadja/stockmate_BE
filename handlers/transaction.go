package handlers

import (
	"strings"
	"time"

	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

type saleItemInput struct {
	ProductID string `json:"product_id" binding:"required"`
	Qty       int    `json:"qty" binding:"required,gt=0"`
}

type saleInput struct {
	Items           []saleItemInput `json:"items" binding:"required,min=1"`
	BranchID        string          `json:"branch_id"`
	MemberID        string          `json:"member_id"`
	RedeemPoints    int             `json:"redeem_points"`
	CouponKode      string          `json:"coupon_kode"`
	IsHutang        bool            `json:"is_hutang"`
	JatuhTempo      string          `json:"jatuh_tempo"`
	DiscountPercent float64         `json:"discount_percent"`
	DiscountRp      int64           `json:"discount_rp"`
	Discount        int64           `json:"discount"`
	Paid            int64           `json:"paid"`
}

// CreateTransaction creates a sale: reduces stock transactionally and computes total + profit.
func CreateTransaction(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	userID := middleware.UserID(c)
	var t models.Tenant
	if err := config.DB.Where("id = ?", tenantID).First(&t).Error; err == nil {
		if !t.IsPro() {
			limits := utils.LimitsForTenant(&t)
			var monthCount int64
			monthStart := time.Now().AddDate(0, 0, -30)
			config.DB.Model(&models.Transaction{}).Where("tenant_id = ? AND created_at >= ?", tenantID, monthStart).Count(&monthCount)
			if int(monthCount) >= limits.MaxTrxMonthly {
				utils.Error(c, 402, "batas transaksi free tercapai, upgrade ke pro untuk transaksi tanpa batas")
				return
			}
		}
	}
	var in saleInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	tx := config.DB.Begin()
	var items []models.TransactionItem
	var total, profit int64
	for _, it := range in.Items {
		var p models.Product
		if err := tx.Where("id = ? AND tenant_id = ?", it.ProductID, tenantID).First(&p).Error; err != nil {
			tx.Rollback()
			utils.Error(c, 404, "product not found: "+it.ProductID)
			return
		}
		if p.Stok < it.Qty {
			tx.Rollback()
			utils.Error(c, 400, "insufficient stock for product "+p.Nama)
			return
		}
		p.Stok -= it.Qty
		if err := tx.Save(&p).Error; err != nil {
			tx.Rollback()
			utils.Error(c, 500, err.Error())
			return
		}
		harga, tier := p.EffectivePrice(it.Qty)
		subtotal := harga * int64(it.Qty)
		itemProfit := (harga - p.HargaBeli) * int64(it.Qty)
		total += subtotal
		profit += itemProfit
		items = append(items, models.TransactionItem{
			ProductID:   p.ID,
			Nama:        p.Nama,
			Qty:         it.Qty,
			HargaJual:   harga,
			HargaBeli:   p.HargaBeli,
			HargaNormal: p.HargaJual,
			TipeHarga:   tier,
			Subtotal:    subtotal,
			Profit:      itemProfit,
		})
		mv := models.StockMovement{
			TenantID:  tenantID,
			BranchID:  in.BranchID,
			ProductID: p.ID,
			Tipe:      "keluar",
			Qty:       it.Qty,
			Catatan:   "Penjualan",
			CreatedBy: userID,
		}
		if err := tx.Create(&mv).Error; err != nil {
			tx.Rollback()
			utils.Error(c, 500, err.Error())
			return
		}
	}
	subtotalAll := total
	discount := in.Discount
	if discount <= 0 {
		discount = in.DiscountRp
	}
	if in.DiscountPercent > 0 {
		discount = int64(float64(subtotalAll) * in.DiscountPercent / 100)
	}
	if discount < 0 {
		discount = 0
	}
	if discount > subtotalAll {
		discount = subtotalAll
	}
	total = subtotalAll - discount
	profit -= discount

	// Coupon after sale discount, before member redeem.
	couponKode := ""
	var couponRp int64
	if ck := strings.ToUpper(strings.TrimSpace(in.CouponKode)); ck != "" {
		var cp models.Coupon
		if err := tx.Where("tenant_id = ? AND kode = ?", tenantID, ck).First(&cp).Error; err != nil {
			tx.Rollback()
			utils.Error(c, 404, "kupon tidak ditemukan")
			return
		}
		disc, msg := cp.Validate(total)
		if msg != "" {
			tx.Rollback()
			utils.Error(c, 400, msg)
			return
		}
		couponKode = cp.Kode
		couponRp = disc
		cp.Terpakai++
		if err := tx.Save(&cp).Error; err != nil {
			tx.Rollback()
			utils.Error(c, 500, err.Error())
			return
		}
		discount += disc
		total -= disc
		profit -= disc
	}

	// Loyalty: redeem points to discount, then earn points from final total.
	pointsRedeemed := 0
	pointsEarned := 0
	var member *models.Member
	if in.MemberID != "" {
		var m models.Member
		if err := tx.Where("id = ? AND tenant_id = ?", in.MemberID, tenantID).First(&m).Error; err != nil {
			tx.Rollback()
			utils.Error(c, 404, "member not found")
			return
		}
		member = &m
		if in.RedeemPoints > 0 {
			if in.RedeemPoints > m.Poin {
				tx.Rollback()
				utils.Error(c, 400, "poin member tidak cukup")
				return
			}
			// 1 poin utuh per kelipatan nilai poin, sisa dibayar tunai. Tidak ada overpay.
			maxByTotal := 0
			if config.App.PointsRpValue > 0 {
				maxByTotal = int(total / config.App.PointsRpValue)
			}
			pointsRedeemed = in.RedeemPoints
			if pointsRedeemed > maxByTotal {
				pointsRedeemed = maxByTotal
			}
			redeemRp := int64(pointsRedeemed) * config.App.PointsRpValue
			discount += redeemRp
			total -= redeemRp
			profit -= redeemRp
		}
		if config.App.PointsEarnPer > 0 && total > 0 {
			pointsEarned = int(total / config.App.PointsEarnPer)
		}
	}
	trx := models.Transaction{
		TenantID:        tenantID,
		BranchID:        in.BranchID,
		MemberID:        in.MemberID,
		Subtotal:        subtotalAll,
		DiscountPercent: in.DiscountPercent,
		DiscountRp:      discount,
		CouponKode:      couponKode,
		CouponRp:        couponRp,
		Total:           total,
		Profit:          profit,
		Items:           items,
		CreatedBy:       userID,
		Paid:            in.Paid,
		PointsEarned:    pointsEarned,
		PointsRedeemed:  pointsRedeemed,
	}
	if err := tx.Create(&trx).Error; err != nil {
		tx.Rollback()
		utils.Error(c, 500, err.Error())
		return
	}
	if member != nil {
		member.Poin = member.Poin - pointsRedeemed + pointsEarned
		member.TotalBelanja += total
		if err := tx.Save(member).Error; err != nil {
			tx.Rollback()
			utils.Error(c, 500, err.Error())
			return
		}
	}
	// Partial payment becomes receivable. Debt must attach to a member.
	var receivable *models.Receivable
	if in.Paid < total {
		if !in.IsHutang || in.MemberID == "" {
			tx.Rollback()
			utils.Error(c, 400, "uang bayar kurang, aktifkan utang dan pilih member")
			return
		}
		if member != nil && member.Plafon > 0 {
			if outstandingDebt(tx, tenantID, member.ID)+total-in.Paid > member.Plafon {
				tx.Rollback()
				utils.Error(c, 400, "melebihi plafon utang member")
				return
			}
		}
		var jatuh *time.Time
		if in.JatuhTempo != "" {
			if t, err := time.Parse("2006-01-02", in.JatuhTempo); err == nil {
				jt := t.Add(23*time.Hour + 59*time.Minute)
				jatuh = &jt
			}
		}
		status := "open"
		if in.Paid > 0 {
			status = "partial"
		}
		r := models.Receivable{
			TenantID:      tenantID,
			MemberID:      in.MemberID,
			TransactionID: trx.ID,
			BranchID:      in.BranchID,
			Total:         total,
			Dibayar:       in.Paid,
			Sisa:          total - in.Paid,
			Status:        status,
			JatuhTempo:    jatuh,
		}
		if err := tx.Create(&r).Error; err != nil {
			tx.Rollback()
			utils.Error(c, 500, err.Error())
			return
		}
		receivable = &r
	}
	if err := tx.Commit().Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, userID, "create", "transaction", trx.ID, "Penjualan "+trx.Kode)
	// Notify low stock async for pro/trial tenants.
	go func() {
		var t models.Tenant
		if err := config.DB.Where("id = ?", tenantID).First(&t).Error; err != nil {
			return
		}
		if !t.IsPro() {
			return
		}
		for _, it := range items {
			var p models.Product
			if err := config.DB.Where("id = ?", it.ProductID).First(&p).Error; err == nil {
				if p.Stok <= p.StokMin {
					utils.NotifyLowStock(tenantID, p.Nama, p.Stok)
					break
				}
			}
		}
	}()
	utils.Created(c, gin.H{"transaction": trx, "receivable": receivable})
}

// ListTransactions lists sales of the tenant.
func ListTransactions(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.Transaction
	q := config.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC")
	if br := c.Query("branch_id"); br != "" {
		q = q.Where("branch_id = ?", br)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// GetTransaction detail.
func GetTransaction(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var trx models.Transaction
	if err := config.DB.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&trx).Error; err != nil {
		utils.Error(c, 404, "transaction not found")
		return
	}
	utils.Success(c, trx)
}
