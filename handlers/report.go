package handlers

import (
	"time"

	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

// Summary returns sales total, profit, transaction count, plus low-stock count.
func Summary(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	branchID := c.Query("branch_id")
	var totalSales, totalProfit int64
	var trxCount, lowCount, productCount int64
	var todaySales, todayProfit, todayTrx int64

	trxQ := config.DB.Model(&models.Transaction{}).Where("tenant_id = ?", tenantID)
	prodQ := config.DB.Model(&models.Product{}).Where("tenant_id = ?", tenantID)
	lowQ := config.DB.Model(&models.Product{}).Where("tenant_id = ? AND stok <= stok_min", tenantID)
	if branchID != "" {
		trxQ = trxQ.Where("branch_id = ? OR branch_id = ''", branchID)
		prodQ = prodQ.Where("branch_id = ? OR branch_id = ''", branchID)
		lowQ = lowQ.Where("branch_id = ? OR branch_id = ''", branchID)
	}
	trxQ.Count(&trxCount)
	type agg struct {
		Total  int64
		Profit int64
	}
	var a agg
	trxQ.Select("COALESCE(SUM(total),0) as total, COALESCE(SUM(profit),0) as profit").Scan(&a)
	totalSales = a.Total
	totalProfit = a.Profit

	prodQ.Count(&productCount)
	lowQ.Count(&lowCount)

	today := time.Now().Truncate(24 * time.Hour)
	todayQ := config.DB.Model(&models.Transaction{}).Where("tenant_id = ? AND created_at >= ?", tenantID, today)
	if branchID != "" {
		todayQ = todayQ.Where("branch_id = ? OR branch_id = ''", branchID)
	}
	var ta agg
	todayQ.Select("COALESCE(SUM(total),0) as total, COALESCE(SUM(profit),0) as profit").Scan(&ta)
	todaySales = ta.Total
	todayProfit = ta.Profit
	todayQ.Count(&todayTrx)

	var lows []models.Product
	lq := config.DB.Where("tenant_id = ? AND stok <= stok_min", tenantID)
	if branchID != "" {
		lq = lq.Where("branch_id = ? OR branch_id = ''", branchID)
	}
	lq.Order("stok ASC").Limit(20).Find(&lows)

	utils.Success(c, gin.H{
		"total_penjualan":   totalSales,
		"total_profit":      totalProfit,
		"jumlah_transaksi":  trxCount,
		"jumlah_produk":     productCount,
		"stok_menipis":      lowCount,
		"omzet_today":       todaySales,
		"profit_today":      todayProfit,
		"transactions_today": todayTrx,
		"total_products":    productCount,
		"low_stocks":        lows,
		"generated_at":      time.Now(),
	})
}

// ReportLowStock returns low stock products for reports.
func ReportLowStock(c *gin.Context) {
	LowStock(c)
}

// TopProducts returns top selling products aggregated from transaction items.
func TopProducts(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var trxs []models.Transaction
	if err := config.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(500).Find(&trxs).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	type stat struct {
		ProductID string `json:"product_id"`
		Nama      string `json:"nama"`
		Qty       int    `json:"qty_terjual"`
		Revenue   int64  `json:"revenue"`
		Profit    int64  `json:"profit"`
	}
	agg := map[string]*stat{}
	for _, t := range trxs {
		for _, it := range t.Items {
			s, ok := agg[it.ProductID]
			if !ok {
				s = &stat{ProductID: it.ProductID, Nama: it.Nama}
				agg[it.ProductID] = s
			}
			s.Qty += it.Qty
			s.Revenue += it.Subtotal
			s.Profit += it.Profit
		}
	}
	out := make([]stat, 0, len(agg))
	for _, v := range agg {
		out = append(out, *v)
	}
	// Simple bubble-style sort by qty desc (data is small).
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].Qty > out[i].Qty {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	if len(out) > 10 {
		out = out[:10]
	}
	utils.Success(c, out)
}

// RestockSuggestions estimates days of stock left from 30 day sales velocity
// and suggests order qty for a 14 day buffer. Sorted most urgent first.
func RestockSuggestions(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	branchID := c.Query("branch_id")
	since := time.Now().AddDate(0, 0, -30)
	trxQ := config.DB.Where("tenant_id = ? AND created_at >= ?", tenantID, since)
	if branchID != "" {
		trxQ = trxQ.Where("branch_id = ? OR branch_id = ''", branchID)
	}
	var trxs []models.Transaction
	if err := trxQ.Limit(1000).Find(&trxs).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	sold := map[string]int{}
	for _, t := range trxs {
		for _, it := range t.Items {
			sold[it.ProductID] += it.Qty
		}
	}
	prodQ := config.DB.Where("tenant_id = ?", tenantID)
	if branchID != "" {
		prodQ = prodQ.Where("branch_id = ? OR branch_id = ''", branchID)
	}
	var products []models.Product
	if err := prodQ.Find(&products).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	type suggestion struct {
		ProductID  string  `json:"product_id"`
		Nama       string  `json:"nama"`
		Stok       int     `json:"stok"`
		AvgPerHari float64 `json:"avg_per_hari"`
		HariTersisa *float64 `json:"hari_tersisa"`
		SaranOrder int     `json:"saran_order"`
		Mendesak   bool    `json:"mendesak"`
	}
	var out []suggestion
	for _, p := range products {
		avg := float64(sold[p.ID]) / 30
		var daysLeft *float64
		if avg > 0 {
			d := float64(p.Stok) / avg
			daysLeft = &d
		}
		need := int(avg*14) - p.Stok
		if need < 0 {
			need = 0
		}
		urgent := p.Stok <= p.StokMin || (daysLeft != nil && *daysLeft <= 7)
		if !urgent && need == 0 {
			continue
		}
		out = append(out, suggestion{
			ProductID:  p.ID,
			Nama:       p.Nama,
			Stok:       p.Stok,
			AvgPerHari: avg,
			HariTersisa: daysLeft,
			SaranOrder: need,
			Mendesak:   urgent,
		})
	}
	// Sort: tanpa estimasi atau tersisa paling sedikit dulu.
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			di := 1e9
			if out[i].HariTersisa != nil {
				di = *out[i].HariTersisa
			}
			dj := 1e9
			if out[j].HariTersisa != nil {
				dj = *out[j].HariTersisa
			}
			if dj < di {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	if out == nil {
		out = []suggestion{}
	}
	utils.Success(c, out)
}
