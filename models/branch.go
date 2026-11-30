package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Branch is a store branch (multi cabang) owned by a tenant.
// Free plan limited to 1 branch, Pro unlimited.
type Branch struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	TenantID  string    `gorm:"size:36;not null;index" json:"tenant_id"`
	Nama      string    `gorm:"size:255;not null" json:"nama"`
	Alamat    string    `gorm:"type:text" json:"alamat"`
	Telepon   string    `gorm:"size:50" json:"telepon"`
	IsDefault bool      `gorm:"default:false" json:"is_default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (b *Branch) BeforeCreate(_ *gorm.DB) error {
	if b.ID == "" {
		b.ID = uuid.NewString()
	}
	return nil
}
