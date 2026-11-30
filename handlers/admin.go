package handlers

import (
	"time"

	"stockmate-backend/config"
	"stockmate-backend/jobs"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
)

// AdminListTenants shows all tenants with owner + last subscription.
func AdminListTenants(c *gin.Context) {
	var tenants []models.Tenant
	if err := config.DB.Order("created_at DESC").Find(&tenants).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	type row struct {
		Tenant           models.Tenant       `json:"tenant"`
		Owner            *models.User        `json:"owner"`
		LastSubscription *models.Subscription `json:"last_subscription"`
		BranchCount      int64               `json:"branch_count"`
		ProductCount     int64               `json:"product_count"`
		UserCount        int64               `json:"user_count"`
		StaffCount       int64               `json:"staff_count"`
	}
	out := make([]row, 0, len(tenants))
	for _, t := range tenants {
		t := t
		var owner models.User
		config.DB.Where("id = ?", t.OwnerID).First(&owner)
		var last models.Subscription
		res := config.DB.Where("tenant_id = ?", t.ID).Order("created_at DESC").First(&last)
		var bc, pc, uc, sc int64
		config.DB.Model(&models.Branch{}).Where("tenant_id = ?", t.ID).Count(&bc)
		config.DB.Model(&models.Product{}).Where("tenant_id = ?", t.ID).Count(&pc)
		config.DB.Model(&models.User{}).Where("tenant_id = ?", t.ID).Count(&uc)
		config.DB.Model(&models.User{}).Where("tenant_id = ? AND role = ?", t.ID, "staff").Count(&sc)
		r := row{Tenant: t, BranchCount: bc, ProductCount: pc, UserCount: uc, StaffCount: sc}
		if owner.ID != "" {
			o := owner
			o.Password = ""
			r.Owner = &o
		}
		if res.Error == nil {
			l := last
			r.LastSubscription = &l
		}
		out = append(out, r)
	}
	utils.Success(c, out)
}

// AdminStats returns global dashboard stats for the superadmin app.
func AdminStats(c *gin.Context) {
	var tenantCount, userCount, productCount, trxCount, feedbackOpen int64
	var revenue, profit int64
	config.DB.Model(&models.Tenant{}).Count(&tenantCount)
	config.DB.Model(&models.User{}).Count(&userCount)
	config.DB.Model(&models.Product{}).Count(&productCount)
	config.DB.Model(&models.Transaction{}).Count(&trxCount)
	config.DB.Model(&models.Feedback{}).Where("status = ?", "open").Count(&feedbackOpen)
	type agg struct {
		Total  int64
		Profit int64
	}
	var a agg
	config.DB.Model(&models.Transaction{}).Select("COALESCE(SUM(total),0) as total, COALESCE(SUM(profit),0) as profit").Scan(&a)
	revenue = a.Total
	profit = a.Profit
	var trialCount, freeCount, proCount, graceCount, staffCount, memberCount int64
	config.DB.Model(&models.Tenant{}).Where("subscription_status = ?", "active").Count(&activeSubs)
	config.DB.Model(&models.Tenant{}).Where("plan = ?", "trial").Count(&trialCount)
	config.DB.Model(&models.Tenant{}).Where("plan = ?", "free").Count(&freeCount)
	config.DB.Model(&models.Tenant{}).Where("plan = ?", "pro").Count(&proCount)
	config.DB.Model(&models.Tenant{}).Where("subscription_status = ?", "grace").Count(&graceCount)
	config.DB.Model(&models.User{}).Where("role = ?", "staff").Count(&staffCount)
	config.DB.Model(&models.Member{}).Count(&memberCount)
	config.DB.Model(&models.Subscription{}).Where("status = ?", "pending").Count(&pendingSubs)
	mrr := proCount * config.App.SubscriptionPrice
	utils.Success(c, gin.H{
		"tenants":             tenantCount,
		"users":               userCount,
		"staff":               staffCount,
		"members":             memberCount,
		"products":            productCount,
		"transactions":        trxCount,
		"revenue_all_tenant":  revenue,
		"profit_all_tenant":   profit,
		"feedback_open":       feedbackOpen,
		"tenants_active":      activeSubs,
		"tenants_trial":       trialCount,
		"tenants_free":        freeCount,
		"tenants_pro":         proCount,
		"tenants_grace":       graceCount,
		"mrr":                 mrr,
		"subscriptions_pending": pendingSubs,
	})
}

// AdminListSubscriptions lists all subscriptions across tenants.
func AdminListSubscriptions(c *gin.Context) {
	var items []models.Subscription
	q := config.DB.Order("created_at DESC")
	if s := c.Query("status"); s != "" {
		q = q.Where("status = ?", s)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// AdminExtendTenant adds months to tenant subscription.
func AdminExtendTenant(c *gin.Context) {
	var in struct {
		Months int `json:"months"`
	}
	_ = c.ShouldBindJSON(&in)
	if in.Months <= 0 {
		in.Months = 1
	}
	var t models.Tenant
	if err := config.DB.Where("id = ?", c.Param("id")).First(&t).Error; err != nil {
		utils.Error(c, 404, "tenant not found")
		return
	}
	base := t.ExpiredAt
	now := time.Now()
	if base == nil || base.Before(now) {
		n := now.AddDate(0, in.Months, 0)
		t.ExpiredAt = &n
	} else {
		n := base.AddDate(0, in.Months, 0)
		t.ExpiredAt = &n
	}
	t.SubscriptionStatus = "active"
	t.Plan = "pro"
	t.GraceEndsAt = nil
	if err := config.DB.Save(&t).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, t)
}

// AdminBlockTenant toggles tenant subscription to expired/active.
func AdminBlockTenant(c *gin.Context) {
	var in struct {
		Blocked *bool `json:"blocked"`
	}
	_ = c.ShouldBindJSON(&in)
	var t models.Tenant
	if err := config.DB.Where("id = ?", c.Param("id")).First(&t).Error; err != nil {
		utils.Error(c, 404, "tenant not found")
		return
	}
	blocked := true
	if in.Blocked != nil {
		blocked = *in.Blocked
	}
	if blocked {
		t.SubscriptionStatus = "expired"
		t.Plan = "free"
	} else {
		t.SubscriptionStatus = "active"
		t.Plan = "pro"
	}
	if err := config.DB.Save(&t).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, t)
}

// AdminListBranches lists all branches with tenant filter.
func AdminListBranches(c *gin.Context) {
	var items []models.Branch
	q := config.DB.Order("created_at DESC")
	if tid := c.Query("tenant_id"); tid != "" {
		q = q.Where("tenant_id = ?", tid)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// AdminListUsers lists users with role filter.
func AdminListUsers(c *gin.Context) {
	var items []models.User
	q := config.DB.Order("created_at DESC")
	if r := c.Query("role"); r != "" {
		q = q.Where("role = ?", r)
	}
	if tid := c.Query("tenant_id"); tid != "" {
		q = q.Where("tenant_id = ?", tid)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// AdminListMembers lists loyalty members across tenants.
func AdminListMembers(c *gin.Context) {
	var items []models.Member
	q := config.DB.Order("created_at DESC")
	if tid := c.Query("tenant_id"); tid != "" {
		q = q.Where("tenant_id = ?", tid)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, fillDebtAll(items))
}

// fillDebtAll annotates members with outstanding debt without tenant filter.
func fillDebtAll(items []models.Member) []models.Member {
	for i := range items {
		items[i].SisaUtang = outstandingDebt(config.DB, items[i].TenantID, items[i].ID)
	}
	return items
}

// AdminListReceivables lists debts across tenants.
func AdminListReceivables(c *gin.Context) {
	var items []models.Receivable
	q := config.DB.Preload("Member").Order("created_at DESC")
	if tid := c.Query("tenant_id"); tid != "" {
		q = q.Where("tenant_id = ?", tid)
	}
	if s := c.Query("status"); s == "open" || s == "partial" || s == "paid" {
		q = q.Where("status = ?", s)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// AdminRunDigest triggers weekly digest manually, optionally for one tenant.
func AdminRunDigest(c *gin.Context) {
	sent, skipped := jobs.RunDigestOnce(c.Query("tenant_id"))
	utils.Success(c, gin.H{"sent": sent, "skipped": skipped, "smtp_ready": utils.DigestEnabled()})
}

// AdminListCoupons lists coupons across tenants with optional tenant filter.
func AdminListCoupons(c *gin.Context) {
	var items []models.Coupon
	q := config.DB.Order("created_at DESC")
	if tid := c.Query("tenant_id"); tid != "" {
		q = q.Where("tenant_id = ?", tid)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}

// AdminMemberStats returns top members by spend for loyalty chart.
func AdminMemberStats(c *gin.Context) {
	var top []models.Member
	if err := config.DB.Order("total_belanja DESC").Limit(10).Find(&top).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	var memberCount, poinBeredar, totalBelanja int64
	config.DB.Model(&models.Member{}).Count(&memberCount)
	type agg struct {
		Poin   int64
		Belanja int64
	}
	var a agg
	config.DB.Model(&models.Member{}).Select("COALESCE(SUM(poin),0) as poin, COALESCE(SUM(total_belanja),0) as belanja").Scan(&a)
	poinBeredar = a.Poin
	totalBelanja = a.Belanja
	utils.Success(c, gin.H{
		"members":       memberCount,
		"poin_beredar":  poinBeredar,
		"total_belanja": totalBelanja,
		"top":           top,
	})
}

// AdminListTransactions lists sales across tenants for support.
func AdminListTransactions(c *gin.Context) {
	var items []models.Transaction
	q := config.DB.Order("created_at DESC")
	if tid := c.Query("tenant_id"); tid != "" {
		q = q.Where("tenant_id = ?", tid)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}
