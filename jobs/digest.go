package jobs

import (
	"fmt"
	"log"
	"time"

	"stockmate-backend/config"
	"stockmate-backend/models"
	"stockmate-backend/utils"
)

// StartDigestJob sends weekly owner digest every interval (default 7 days).
func StartDigestJob(interval time.Duration) {
	if interval <= 0 {
		interval = 7 * 24 * time.Hour
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			<-ticker.C
			RunDigestOnce("")
		}
	}()
}

// RunDigestOnce sends a 7 day recap to owners with digest enabled.
// If tenantID is set, only that tenant is processed (for manual trigger).
func RunDigestOnce(tenantID string) (sent, skipped int) {
	if !utils.DigestEnabled() {
		log.Println("digest skipped: SMTP belum dikonfigurasi")
		return 0, 0
	}
	q := config.DB.Where("digest_email = ?", true)
	if tenantID != "" {
		q = q.Where("id = ?", tenantID)
	}
	var tenants []models.Tenant
	if err := q.Find(&tenants).Error; err != nil {
		return 0, 0
	}
	since := time.Now().AddDate(0, 0, -7)
	for _, t := range tenants {
		var owner models.User
		if err := config.DB.Where("id = ?", t.OwnerID).First(&owner).Error; err != nil || owner.Email == "" {
			skipped++
			continue
		}
		var trxs []models.Transaction
		config.DB.Where("tenant_id = ? AND created_at >= ?", t.ID, since).Find(&trxs)
		var omzet, profit int64
		for _, tr := range trxs {
			omzet += tr.Total
			profit += tr.Profit
		}
		var lowCount, openDebt, debtRp int64
		config.DB.Model(&models.Product{}).Where("tenant_id = ? AND stok <= stok_min", t.ID).Count(&lowCount)
		config.DB.Model(&models.Receivable{}).Where("tenant_id = ? AND status != ?", t.ID, "paid").Count(&openDebt)
		type sum struct {
			Sisa int64
		}
		var s sum
		config.DB.Model(&models.Receivable{}).Where("tenant_id = ? AND status != ?", t.ID, "paid").Select("COALESCE(SUM(sisa),0) as sisa").Scan(&s)
		debtRp = s.Sisa
		body := fmt.Sprintf(`<h2>Ringkas 7 hari: %s</h2>
<ul><li>Omzet: Rp%d</li><li>Profit: Rp%d</li><li>Transaksi: %d</li>
<li>Produk menipis: %d</li><li>Piutang terbuka: %d (Rp%d)</li>
<li>Paket: %s (%s)</li></ul><p>Buka aplikasi StockMate untuk detail.</p>`,
			t.NamaToko, omzet, profit, len(trxs), lowCount, openDebt, debtRp, t.Plan, t.SubscriptionStatus)
		if err := utils.SendMail(owner.Email, "Ringkasan mingguan "+t.NamaToko, body); err != nil {
			log.Printf("digest gagal ke %s: %v", owner.Email, err)
			skipped++
			continue
		}
		sent++
	}
	log.Printf("digest selesai: terkirim %d, lewati %d", sent, skipped)
	return sent, skipped
}
