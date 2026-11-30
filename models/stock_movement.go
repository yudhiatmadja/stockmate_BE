package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// StockMovement records every stock in/out change.
// Tipe: masuk | keluar
type StockMovement struct {
	ID        string    `gorm:"primaryKey;size:36" json:"id"`
	TenantID  string    `gorm:"size:36;not null;index" json:"tenant_id"`
	BranchID  string    `gorm:"size:36;index" json:"branch_id"`
	ProductID string    `gorm:"size:36;not null;index" json:"product_id"`
	Tipe      string    `gorm:"size:20;not null;index" json:"tipe"`
	Qty       int       `gorm:"not null" json:"qty"`
	Catatan   string    `gorm:"type:text" json:"catatan"`
	CreatedBy string    `gorm:"size:36" json:"created_by"`
	CreatedAt time.Time `json:"created_at"`

	Product *Product `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

func (s *StockMovement) BeforeCreate(_ *gorm.DB) error {
	if s.ID == "" {
		s.ID = uuid.NewString()
	}
	return nil
}
