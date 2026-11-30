package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// ReturnItem is one returned line.
type ReturnItem struct {
	ProductID string `json:"product_id"`
	Nama      string `json:"nama"`
	Qty       int    `json:"qty"`
	Refund    int64  `json:"refund"`
}

// SaleReturn records a sales return: stock restored, totals corrected.
type SaleReturn struct {
	ID              string       `gorm:"primaryKey;size:36" json:"id"`
	TenantID        string       `gorm:"size:36;not null;index" json:"tenant_id"`
	TransactionID   string       `gorm:"size:36;not null;index" json:"transaction_id"`
	BranchID        string       `gorm:"size:36;index" json:"branch_id"`
	MemberID        string       `gorm:"size:36;index" json:"member_id"`
	Items           []ReturnItem `gorm:"serializer:json;type:text" json:"items"`
	TotalRefund     int64        `gorm:"default:0" json:"total_refund"`
	PointsDikoreksi int          `gorm:"default:0" json:"points_dikoreksi"`
	Alasan          string       `gorm:"type:text" json:"alasan"`
	CreatedBy       string       `gorm:"size:36" json:"created_by"`
	CreatedAt       time.Time    `json:"created_at"`
}

func (r *SaleReturn) BeforeCreate(_ *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.NewString()
	}
	return nil
}
