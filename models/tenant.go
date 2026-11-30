package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Tenant represents one store owner.
// Plan: free | trial | pro
// SubscriptionStatus: trial | active | grace | expired | free
// Grace means pro expired but still full access until GraceEndsAt.
type Tenant struct {
	ID                 string     `gorm:"primaryKey;size:36" json:"id"`
	NamaToko           string     `gorm:"size:255;not null" json:"nama_toko"`
	OwnerID            string     `gorm:"size:36" json:"owner_id"`
	Alamat             string     `gorm:"type:text" json:"alamat"`
	Telepon            string     `gorm:"size:50" json:"telepon"`
	Plan               string     `gorm:"size:20;default:trial;index" json:"plan"`
	SubscriptionStatus string     `gorm:"size:20;default:trial;index" json:"subscription_status"`
	TrialEndsAt        *time.Time `json:"trial_ends_at"`
	ExpiredAt          *time.Time `json:"expired_at"`
	GraceEndsAt        *time.Time `json:"grace_ends_at"`
	WarnaAksen         string     `gorm:"size:20;default:#1976d2" json:"warna_aksen"`
	DigestEmail        bool       `gorm:"default:true" json:"digest_email"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

func (t *Tenant) BeforeCreate(_ *gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	if t.SubscriptionStatus == "" {
		t.SubscriptionStatus = "trial"
	}
	if t.Plan == "" {
		t.Plan = "trial"
	}
	return nil
}

// IsPro returns true when tenant has active paid access (trial, pro active, or grace).
func (t *Tenant) IsPro() bool {
	if t.Plan == "pro" && (t.SubscriptionStatus == "active" || t.SubscriptionStatus == "grace") {
		if t.SubscriptionStatus == "grace" {
			if t.GraceEndsAt == nil {
				return true
			}
			return time.Now().Before(*t.GraceEndsAt)
		}
		return true
	}
	if t.Plan == "trial" && t.SubscriptionStatus == "trial" {
		if t.TrialEndsAt == nil {
			return true
		}
		return time.Now().Before(*t.TrialEndsAt)
	}
	return false
}

// InGrace returns true when pro expired but within grace period.
func (t *Tenant) InGrace() bool {
	if t.SubscriptionStatus != "grace" || t.GraceEndsAt == nil {
		return false
	}
	return time.Now().Before(*t.GraceEndsAt)
}

// GraceDaysLeft returns remaining grace days, 0 when not in grace.
func (t *Tenant) GraceDaysLeft() int {
	if !t.InGrace() {
		return 0
	}
	d := int(t.GraceEndsAt.Sub(time.Now()).Hours() / 24)
	if d < 0 {
		return 0
	}
	return d
}

// DaysLeft returns remaining trial or subscription days.
func (t *Tenant) DaysLeft() int {
	now := time.Now()
	if t.Plan == "trial" && t.TrialEndsAt != nil {
		d := int(t.TrialEndsAt.Sub(now).Hours() / 24)
		if d < 0 {
			return 0
		}
		return d
	}
	if t.ExpiredAt != nil {
		d := int(t.ExpiredAt.Sub(now).Hours() / 24)
		if d < 0 {
			return 0
		}
		return d
	}
	return 0
}
