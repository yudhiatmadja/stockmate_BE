package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Feedback is tenant report/feature request.
// Kategori: bug | fitur | lainnya
// Status: open | progress | done
type Feedback struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	TenantID  string    `gorm:"size:36;not null;index" json:"tenant_id"`
	UserID    string    `gorm:"size:36;index" json:"user_id"`
	Kategori  string    `gorm:"size:20;default:lainnya;index" json:"kategori"`
	Pesan     string    `gorm:"type:text;not null" json:"pesan"`
	Status    string    `gorm:"size:20;default:open;index" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (f *Feedback) BeforeCreate(_ *gorm.DB) error {
	if f.ID == "" {
		f.ID = uuid.NewString()
	}
	if f.Kategori == "" {
		f.Kategori = "lainnya"
	}
	if f.Status == "" {
		f.Status = "open"
	}
	return nil
}
