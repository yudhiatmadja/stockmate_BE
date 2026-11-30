package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Subscription is a monthly or yearly subscription payment.
// Duration: monthly | yearly. Status: pending | paid | expired | failed
type Subscription struct {
	ID              string     `gorm:"primaryKey;size:36" json:"id"`
	TenantID        string     `gorm:"size:36;not null;index" json:"tenant_id"`
	Amount          int64      `gorm:"default:25000" json:"amount"`
	Duration        string     `gorm:"size:20;default:monthly" json:"duration"`
	Months          int        `gorm:"default:1" json:"months"`
	Status          string     `gorm:"size:20;default:pending;index" json:"status"`
	MidtransOrderID string     `gorm:"size:100;uniqueIndex" json:"midtrans_order_id"`
	SnapToken       string     `gorm:"size:255" json:"snap_token"`
	RedirectURL     string     `gorm:"size:512" json:"redirect_url"`
	ExpiredAt       *time.Time `json:"expired_at"`
	PaidAt          *time.Time `json:"paid_at"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

func (s *Subscription) BeforeCreate(_ *gorm.DB) error {
	if s.ID == "" {
		s.ID = uuid.NewString()
	}
	if s.MidtransOrderID == "" {
		s.MidtransOrderID = "SUBS-" + time.Now().Format("20060102-150405") + "-" + s.ID[:8]
	}
	if s.Duration == "" {
		s.Duration = "monthly"
	}
	if s.Months <= 0 {
		s.Months = 1
	}
	return nil
}
