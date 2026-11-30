package handlers

import (
	"crypto/sha512"
	"encoding/hex"
	"time"

	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

// CreateSubscription creates a pending subscription order and returns Snap token.
// Body optional: { duration: monthly | yearly }. Yearly 12 bulan harga miring.
func CreateSubscription(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	if tenantID == "" {
		utils.Error(c, 400, "tenant required")
		return
	}
	var tenant models.Tenant
	if err := config.DB.Where("id = ?", tenantID).First(&tenant).Error; err != nil {
		utils.Error(c, 404, "tenant not found")
		return
	}
	var body struct {
		Duration string `json:"duration"`
	}
	_ = c.ShouldBindJSON(&body)
	duration := body.Duration
	if duration != "yearly" {
		duration = "monthly"
	}
	amount := config.App.SubscriptionPrice
	months := 1
	if duration == "yearly" {
		amount = config.App.SubscriptionYearlyPrice
		months = 12
	}
	sub := models.Subscription{
		TenantID: tenantID,
		Amount:   amount,
		Duration: duration,
		Months:   months,
		Status:   "pending",
	}
	if err := config.DB.Create(&sub).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	snap, err := utils.CreateSnapTransaction(sub.MidtransOrderID, amount)
	if err != nil {
		// Keep pending subscription so it can be retried; return error clearly.
		utils.Error(c, 502, "failed to create midtrans transaction: "+err.Error())
		return
	}
	sub.SnapToken = snap.Token
	sub.RedirectURL = snap.RedirectURL
	if err := config.DB.Save(&sub).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Created(c, sub)
}

// ListSubscriptions returns subscription history of the tenant.
func ListSubscriptions(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.Subscription
	if err := config.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// ActiveSubscription returns the latest paid subscription + tenant status.
func ActiveSubscription(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var tenant models.Tenant
	if err := config.DB.Where("id = ?", tenantID).First(&tenant).Error; err != nil {
		utils.Error(c, 404, "tenant not found")
		return
	}
	var last models.Subscription
	config.DB.Where("tenant_id = ? AND status = ?", tenantID, "paid").Order("paid_at DESC").First(&last)
	limits := utils.LimitsForTenant(&tenant)
	var prodCount, branchCount, monthTrx int64
	config.DB.Model(&models.Product{}).Where("tenant_id = ?", tenantID).Count(&prodCount)
	config.DB.Model(&models.Branch{}).Where("tenant_id = ?", tenantID).Count(&branchCount)
	monthStart := time.Now().AddDate(0, 0, -30)
	config.DB.Model(&models.Transaction{}).Where("tenant_id = ? AND created_at >= ?", tenantID, monthStart).Count(&monthTrx)
	utils.Success(c, gin.H{
		"tenant":      tenant,
		"last_paid":   last,
		"plan":        tenant.Plan,
		"status":      tenant.SubscriptionStatus,
		"days_left":   tenant.DaysLeft(),
		"in_grace":    tenant.InGrace(),
		"grace_days":  tenant.GraceDaysLeft(),
		"is_pro":      tenant.IsPro(),
		"limits":      limits,
		"usage":       gin.H{"products": prodCount, "branches": branchCount, "trx_30d": monthTrx},
		"price":       config.App.SubscriptionPrice,
		"yearly_price": config.App.SubscriptionYearlyPrice,
		"trial_days":  config.App.TrialDays,
		"free_quotas": utils.FreeLimits(),
	})
}

// PlanInfo returns freemium vs pro comparison for paywall UI.
func PlanInfo(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var tenant models.Tenant
	if err := config.DB.Where("id = ?", tenantID).First(&tenant).Error; err != nil {
		utils.Error(c, 404, "tenant not found")
		return
	}
	utils.Success(c, gin.H{
		"plan":            tenant.Plan,
		"status":          tenant.SubscriptionStatus,
		"pro":             utils.ProLimits(),
		"free":            utils.FreeLimits(),
		"price":           config.App.SubscriptionPrice,
		"yearly_price":    config.App.SubscriptionYearlyPrice,
		"points_earn_per": config.App.PointsEarnPer,
		"points_rp_value": config.App.PointsRpValue,
	})
}

// Reminders returns H-3 flags for trial and subscription expiry for banner UI.
func Reminders(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var tenant models.Tenant
	if err := config.DB.Where("id = ?", tenantID).First(&tenant).Error; err != nil {
		utils.Error(c, 404, "tenant not found")
		return
	}
	days := tenant.DaysLeft()
	needsReminder := days <= 3
	kind := ""
	if tenant.Plan == "trial" && tenant.SubscriptionStatus == "trial" {
		kind = "trial"
	} else if tenant.SubscriptionStatus == "active" {
		kind = "pro"
	} else if tenant.InGrace() {
		kind = "grace"
		days = tenant.GraceDaysLeft()
		needsReminder = true
	} else if tenant.SubscriptionStatus == "expired" {
		kind = "expired"
		needsReminder = true
	} else {
		kind = "free"
		needsReminder = false
	}
	utils.Success(c, gin.H{
		"plan":           tenant.Plan,
		"status":         tenant.SubscriptionStatus,
		"days_left":      days,
		"needs_reminder": needsReminder,
		"kind":           kind,
		"message":        reminderMessage(kind, days),
	})
}

func reminderMessage(kind string, days int) string {
	switch kind {
	case "trial":
		if days <= 0 {
			return "Trial habis, akun turun ke Free. Upgrade Pro Rp25.000 per bulan."
		}
		if days <= 3 {
			return "Trial sisa " + utils.Itoa(days) + " hari. Segera upgrade Pro agar tidak turun ke Free."
		}
		return "Trial sisa " + utils.Itoa(days) + " hari. Semua fitur Pro terbuka."
	case "pro":
		if days <= 3 {
			return "Langganan sisa " + utils.Itoa(days) + " hari. Perpanjang Rp25.000 agar fitur tetap penuh."
		}
		return "Pro aktif, sisa " + utils.Itoa(days) + " hari."
	case "expired":
		return "Langganan habis. Perpanjang untuk buka semua fitur."
	case "grace":
		return "Masa tenggang sisa " + utils.Itoa(days) + " hari. Masih full akses, segera perpanjang agar tidak turun ke Free."
	default:
		return "Paket Free terbatas. Upgrade Pro Rp25.000 per bulan untuk fitur penuh."
	}
}

type notificationInput struct {
	OrderID           string `json:"order_id"`
	StatusCode        string `json:"status_code"`
	GrossAmount       string `json:"gross_amount"`
	TransactionStatus string `json:"transaction_status"`
	FraudStatus       string `json:"fraud_status"`
	PaymentType       string `json:"payment_type"`
	SignatureKey      string `json:"signature_key"`
}

// MidtransNotification handles Midtrans payment webhook.
func MidtransNotification(c *gin.Context) {
	var in notificationInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	// Verify signature: SHA512(order_id + status_code + gross_amount + server_key)
	raw := in.OrderID + in.StatusCode + in.GrossAmount + config.App.MidtransServerKey
	sum := sha512.Sum512([]byte(raw))
	expected := hex.EncodeToString(sum[:])
	if expected != in.SignatureKey {
		utils.Error(c, 403, "invalid signature")
		return
	}
	var sub models.Subscription
	if err := config.DB.Where("midtrans_order_id = ?", in.OrderID).First(&sub).Error; err != nil {
		utils.Error(c, 404, "subscription order not found")
		return
	}
	now := time.Now()
	switch in.TransactionStatus {
	case "capture", "settlement":
		if in.FraudStatus == "deny" {
			sub.Status = "failed"
			config.DB.Save(&sub)
			break
		}
		sub.Status = "paid"
		sub.PaidAt = &now
		months := sub.Months
		if months <= 0 {
			months = 1
		}
		exp := now.AddDate(0, months, 0)
		sub.ExpiredAt = &exp
		config.DB.Save(&sub)
		// Activate tenant to pro for the paid duration.
		var tenant models.Tenant
		if err := config.DB.Where("id = ?", sub.TenantID).First(&tenant).Error; err == nil {
			tenant.SubscriptionStatus = "active"
			tenant.Plan = "pro"
			tenant.ExpiredAt = &exp
			tenant.GraceEndsAt = nil
			config.DB.Save(&tenant)
		}
	case "pending":
		sub.Status = "pending"
		config.DB.Save(&sub)
	case "deny", "cancel", "expire", "failure":
		sub.Status = "failed"
		if in.TransactionStatus == "expire" {
			sub.Status = "expired"
		}
		config.DB.Save(&sub)
	default:
		sub.Status = in.TransactionStatus
		config.DB.Save(&sub)
	}
	utils.Success(c, gin.H{"ok": true})
}
