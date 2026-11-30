package jobs

import (
	"log"
	"time"

	"stockmate-backend/config"
	"stockmate-backend/models"
	"stockmate-backend/utils"
)

// StartExpiryJob runs a ticker that downgrades expired trials to free
// and marks expired paid tenants. Trial default 14 hari.
func StartExpiryJob(interval time.Duration) {
	if interval <= 0 {
		interval = time.Hour
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			RunExpiryOnce()
			<-ticker.C
		}
	}()
}

// RunExpiryOnce performs one pass of expiry handling.
func RunExpiryOnce() {
	now := time.Now()
	// Trial habis -> jadi free.
	var trials []models.Tenant
	if err := config.DB.Where("plan = ? AND subscription_status = ?", "trial", "trial").Find(&trials).Error; err == nil {
		for _, t := range trials {
			if t.TrialEndsAt != nil && now.After(*t.TrialEndsAt) {
				t.Plan = "free"
				t.SubscriptionStatus = "free"
				if err := config.DB.Save(&t).Error; err == nil {
					log.Printf("tenant %s trial habis, turun ke free", t.ID)
				}
			} else if t.TrialEndsAt == nil && t.ExpiredAt != nil && now.After(*t.ExpiredAt) {
				t.Plan = "free"
				t.SubscriptionStatus = "free"
				t.TrialEndsAt = t.ExpiredAt
				config.DB.Save(&t)
			}
		}
	}
	// Pro habis -> masa tenggang dulu (tetap full akses), lalu expired.
	var actives []models.Tenant
	if err := config.DB.Where("subscription_status = ?", "active").Find(&actives).Error; err == nil {
		for _, t := range actives {
			if t.ExpiredAt != nil && now.After(*t.ExpiredAt) {
				graceDays := config.App.GraceDays
				if graceDays < 0 {
					graceDays = 0
				}
				graceEnd := t.ExpiredAt.AddDate(0, 0, graceDays)
				if graceEnd.After(now) {
					t.SubscriptionStatus = "grace"
					t.GraceEndsAt = &graceEnd
					if err := config.DB.Save(&t).Error; err == nil {
						log.Printf("tenant %s masuk masa tenggang sampai %s", t.ID, graceEnd.Format("2006-01-02"))
						tokens := utils.TenantPushTokens(t.ID)
						utils.SendExpoPush(tokens, "Masuk masa tenggang", "Langganan habis, masih full akses. Perpanjang agar tidak turun ke Free.", map[string]interface{}{"type": "subscription"})
					}
				} else {
					expireTenant(&t)
				}
			}
		}
	}
	// Grace habis -> jadi expired (batas tulis, baca tetap bisa), plan free.
	var graces []models.Tenant
	if err := config.DB.Where("subscription_status = ?", "grace").Find(&graces).Error; err == nil {
		for _, t := range graces {
			if t.GraceEndsAt == nil || now.After(*t.GraceEndsAt) {
				expireTenant(&t)
			}
		}
	}
}

func expireTenant(t *models.Tenant) {
	t.SubscriptionStatus = "expired"
	t.Plan = "free"
	t.GraceEndsAt = nil
	if err := config.DB.Save(t).Error; err == nil {
		log.Printf("tenant %s langganan habis", t.ID)
		tokens := utils.TenantPushTokens(t.ID)
		utils.SendExpoPush(tokens, "Langganan habis", "Perpanjang untuk buka semua fitur.", map[string]interface{}{"type": "subscription"})
	}
}

// RunReminderOnce sends H-3 reminders for trial ending and pro expiring.
func RunReminderOnce() {
	now := time.Now()
	var tenants []models.Tenant
	if err := config.DB.Find(&tenants).Error; err != nil {
		return
	}
	for _, t := range tenants {
		var deadline *time.Time
		var kind string
		if t.Plan == "trial" && t.SubscriptionStatus == "trial" && t.TrialEndsAt != nil {
			deadline = t.TrialEndsAt
			kind = "trial"
		} else if t.SubscriptionStatus == "active" && t.ExpiredAt != nil {
			deadline = t.ExpiredAt
			kind = "pro"
		} else {
			continue
		}
		days := int(deadline.Sub(now).Hours() / 24)
		if days < 0 || days > 3 {
			continue
		}
		tokens := utils.TenantPushTokens(t.ID)
		if len(tokens) == 0 {
			continue
		}
		if kind == "trial" {
			body := "Trial sisa " + utils.Itoa(days) + " hari. Upgrade Pro Rp25.000 per bulan agar tidak turun ke Free."
			utils.SendExpoPush(tokens, "Trial segera habis", body, map[string]interface{}{"type": "reminder", "days_left": days})
		} else {
			body := "Langganan sisa " + utils.Itoa(days) + " hari. Perpanjang Rp25.000 agar fitur tetap penuh."
			utils.SendExpoPush(tokens, "Langganan segera habis", body, map[string]interface{}{"type": "reminder", "days_left": days})
		}
		log.Printf("reminder H-3 terkirim ke tenant %s sisa %d hari", t.ID, days)
	}
}

// RunReceivableReminderOnce pushes H-1 due reminders for open receivables.
// Only tenants with push access (trial/pro) are notified.
func RunReceivableReminderOnce() {
	now := time.Now()
	start := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
	end := start.AddDate(0, 0, 1)
	var items []models.Receivable
	if err := config.DB.Preload("Member").Where("status != ? AND jatuh_tempo IS NOT NULL AND jatuh_tempo >= ? AND jatuh_tempo < ?", "paid", start, end).Find(&items).Error; err != nil {
		return
	}
	byTenant := map[string][]models.Receivable{}
	for _, r := range items {
		byTenant[r.TenantID] = append(byTenant[r.TenantID], r)
	}
	for tenantID, list := range byTenant {
		var t models.Tenant
		if err := config.DB.Where("id = ?", tenantID).First(&t).Error; err != nil || !t.IsPro() {
			continue
		}
		tokens := utils.TenantPushTokens(tenantID)
		if len(tokens) == 0 {
			continue
		}
		var total int64
		for _, r := range list {
			total += r.Sisa
		}
		first := list[0]
		name := first.Member.Nama
		if name == "" {
			name = "pelanggan"
		}
		body := "Piutang " + name + " Rp" + utils.Itoa(int(total)) + " jatuh tempo besok."
		if len(list) > 1 {
			body = utils.Itoa(len(list)) + " piutang total Rp" + utils.Itoa(int(total)) + " jatuh tempo besok."
		}
		utils.SendExpoPush(tokens, "Jatuh tempo besok", body, map[string]interface{}{"type": "receivable"})
		log.Printf("reminder tempo H-1 terkirim ke tenant %s (%d piutang)", tenantID, len(list))
	}
}

// StartReminderJob runs H-3 subscription and H-1 due reminders daily.
func StartReminderJob(interval time.Duration) {
	if interval <= 0 {
		interval = 24 * time.Hour
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			RunReminderOnce()
			RunReceivableReminderOnce()
			<-ticker.C
		}
	}()
}

// StartLowStockJob checks low stock every interval and pushes notif to pro/trial tenants.
func StartLowStockJob(interval time.Duration) {
	if interval <= 0 {
		interval = 6 * time.Hour
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			<-ticker.C
			RunLowStockOnce()
		}
	}()
}

// RunLowStockOnce notifies tenants with low stock products.
func RunLowStockOnce() {
	var tenants []models.Tenant
	if err := config.DB.Find(&tenants).Error; err != nil {
		return
	}
	for _, t := range tenants {
		if !t.IsPro() {
			continue
		}
		var lows []models.Product
		if err := config.DB.Where("tenant_id = ? AND stok <= stok_min", t.ID).Limit(5).Find(&lows).Error; err != nil {
			continue
		}
		if len(lows) == 0 {
			continue
		}
		tokens := utils.TenantPushTokens(t.ID)
		if len(tokens) == 0 {
			continue
		}
		body := "Ada " + utils.Itoa(len(lows)) + " produk stok menipis: " + lows[0].Nama
		utils.SendExpoPush(tokens, "Stok menipis", body, map[string]interface{}{"type": "low_stock"})
	}
}
