package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Receivable is a customer debt from a partially paid sale.
// Status: open | partial | paid.
type Receivable struct {
	ID            string     `gorm:"primaryKey;size:36" json:"id"`
	TenantID      string     `gorm:"size:36;not null;index" json:"tenant_id"`
	MemberID      string     `gorm:"size:36;index" json:"member_id"`
	TransactionID string     `gorm:"size:36;index" json:"transaction_id"`
	BranchID      string     `gorm:"size:36;index" json:"branch_id"`
	Total         int64      `gorm:"default:0" json:"total"`
	Dibayar       int64      `gorm:"default:0" json:"dibayar"`
	Sisa          int64      `gorm:"default:0" json:"sisa"`
	Status        string     `gorm:"size:20;default:open;index" json:"status"`
	JatuhTempo    *time.Time `json:"jatuh_tempo"`
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`

	Member *Member `gorm:"foreignKey:MemberID" json:"member,omitempty"`
}

func (r *Receivable) BeforeCreate(_ *gorm.DB) error {
	if r.ID == "" {
		r.ID = uuid.NewString()
	}
	return nil
}

// ReceivablePayment is one installment toward a receivable.
type ReceivablePayment struct {
	ID           string    `gorm:"primaryKey;size:36" json:"id"`
	ReceivableID string    `gorm:"size:36;not null;index" json:"receivable_id"`
	TenantID     string    `gorm:"size:36;not null;index" json:"tenant_id"`
	Amount       int64     `gorm:"not null" json:"amount"`
	CreatedBy    string    `gorm:"size:36" json:"created_by"`
	CreatedAt    time.Time `json:"created_at"`
}

func (p *ReceivablePayment) BeforeCreate(_ *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	return nil
}
