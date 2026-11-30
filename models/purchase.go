package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Purchase is the buy history from a supplier (riwayat supplier).
// Creating a purchase increases product stock.
type Purchase struct {
	ID         string    `gorm:"primaryKey;size:36" json:"id"`
	TenantID   string    `gorm:"size:36;not null;index" json:"tenant_id"`
	BranchID   string    `gorm:"size:36;index" json:"branch_id"`
	SupplierID string    `gorm:"size:36;not null;index" json:"supplier_id"`
	ProductID  string    `gorm:"size:36;not null;index" json:"product_id"`
	Qty        int       `gorm:"not null" json:"qty"`
	HargaBeli  int64     `gorm:"default:0" json:"harga_beli"`
	Tanggal    time.Time `gorm:"index" json:"tanggal"`
	CreatedAt  time.Time `json:"created_at"`

	Supplier *Supplier `gorm:"foreignKey:SupplierID" json:"supplier,omitempty"`
	Product  *Product  `gorm:"foreignKey:ProductID" json:"product,omitempty"`
}

func (p *Purchase) BeforeCreate(_ *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	if p.Tanggal.IsZero() {
		p.Tanggal = time.Now()
	}
	return nil
}
