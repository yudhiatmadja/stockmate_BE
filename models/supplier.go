package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Supplier belongs to a tenant.
type Supplier struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	TenantID  string    `gorm:"size:36;not null;index" json:"tenant_id"`
	Nama      string    `gorm:"size:255;not null" json:"nama"`
	Kontak    string    `gorm:"size:100" json:"kontak"`
	Alamat    string    `gorm:"type:text" json:"alamat"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (s *Supplier) BeforeCreate(_ *gorm.DB) error {
	if s.ID == "" {
		s.ID = uuid.NewString()
	}
	return nil
}
