package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AuditLog records who changed what (audit log aktivitas).
type AuditLog struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	TenantID  string    `gorm:"size:36;index" json:"tenant_id"`
	UserID    string    `gorm:"size:36;index" json:"user_id"`
	UserName  string    `gorm:"size:255" json:"user_name"`
	Aksi      string    `gorm:"size:50;index" json:"aksi"`
	Entitas   string    `gorm:"size:50;index" json:"entitas"`
	EntitasID string    `gorm:"size:36;index" json:"entitas_id"`
	Detail    string    `gorm:"type:text" json:"detail"`
	CreatedAt time.Time `json:"created_at"`
}

func (a *AuditLog) BeforeCreate(_ *gorm.DB) error {
	if a.ID == "" {
		a.ID = uuid.NewString()
	}
	return nil
}
