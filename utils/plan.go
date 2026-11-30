package utils

import (
	"stockmate-backend/config"
	"stockmate-backend/models"
)

// PlanLimits describes freemium vs pro limits.
type PlanLimits struct {
	MaxProducts   int  `json:"max_products"`
	MaxTrxMonthly int  `json:"max_trx_monthly"`
	MaxBranches   int  `json:"max_branches"`
	MultiBranch   bool `json:"multi_branch"`
	ExportReport  bool `json:"export_report"`
	PushNotif     bool `json:"push_notif"`
}

// FreeLimits returns limits for free plan from env.
func FreeLimits() PlanLimits {
	return PlanLimits{
		MaxProducts:   config.App.FreeMaxProducts,
		MaxTrxMonthly: config.App.FreeMaxTrxMonthly,
		MaxBranches:   config.App.FreeMaxBranches,
		MultiBranch:   false,
		ExportReport:  false,
		PushNotif:     false,
	}
}

// ProLimits returns unlimited limits for trial and pro.
func ProLimits() PlanLimits {
	return PlanLimits{
		MaxProducts:   1000000,
		MaxTrxMonthly: 1000000,
		MaxBranches:   1000000,
		MultiBranch:   true,
		ExportReport:  true,
		PushNotif:     true,
	}
}

// LimitsForTenant picks limits based on tenant plan and status.
func LimitsForTenant(t *models.Tenant) PlanLimits {
	if t == nil {
		return FreeLimits()
	}
	if t.IsPro() {
		return ProLimits()
	}
	if t.Plan == "free" {
		return FreeLimits()
	}
	return FreeLimits()
}
