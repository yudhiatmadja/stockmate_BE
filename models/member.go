package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Member is a customer loyalty member of a tenant.
// Poin earned 1 per PointsEarnPer rupiah, redeemable to discount.
// Plafon caps total outstanding debt, 0 means unlimited.
type Member struct {
	ID           string    `gorm:"primaryKey;size:36" json:"id"`
	TenantID     string    `gorm:"size:36;not null;index" json:"tenant_id"`
	Nama         string    `gorm:"size:255;not null" json:"nama"`
	Telepon      string    `gorm:"size:50;index" json:"telepon"`
	Poin         int       `gorm:"default:0" json:"poin"`
	TotalBelanja int64     `gorm:"default:0" json:"total_belanja"`
	Plafon       int64     `gorm:"default:0" json:"plafon"`
	SisaUtang    int64     `gorm:"-" json:"sisa_utang"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (m *Member) BeforeCreate(_ *gorm.DB) error {
	if m.ID == "" {
		m.ID = uuid.NewString()
	}
	return nil
}
