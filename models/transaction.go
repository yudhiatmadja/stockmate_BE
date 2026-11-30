package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TransactionItem is one line item inside a sale transaction.
type TransactionItem struct {
	ProductID   string `json:"product_id"`
	Nama        string `json:"nama"`
	Qty         int    `json:"qty"`
	HargaJual   int64  `json:"harga_jual"`
	HargaBeli   int64  `json:"harga_beli"`
	HargaNormal int64  `json:"harga_normal"`
	TipeHarga   string `json:"tipe_harga"`
	Subtotal    int64  `json:"subtotal"`
	Profit      int64  `json:"profit"`
}

// Transaction is a sales transaction (penjualan).
type Transaction struct {
	ID              string            `gorm:"primaryKey;size:36" json:"id"`
	TenantID        string            `gorm:"size:36;not null;index" json:"tenant_id"`
	BranchID        string            `gorm:"size:36;index" json:"branch_id"`
	MemberID        string            `gorm:"size:36;index" json:"member_id"`
	Kode            string            `gorm:"size:100;index" json:"kode"`
	Subtotal        int64             `gorm:"default:0" json:"subtotal"`
	DiscountPercent float64           `gorm:"default:0" json:"discount_percent"`
	DiscountRp      int64             `gorm:"default:0" json:"discount_rp"`
	CouponKode      string            `gorm:"size:50" json:"coupon_kode"`
	CouponRp        int64             `gorm:"default:0" json:"coupon_rp"`
	Total           int64             `gorm:"default:0" json:"total"`
	Profit          int64             `gorm:"default:0" json:"profit"`
	Paid            int64             `gorm:"default:0" json:"paid"`
	RefundedRp      int64             `gorm:"default:0" json:"refunded_rp"`
	PointsEarned    int               `gorm:"default:0" json:"points_earned"`
	PointsRedeemed  int               `gorm:"default:0" json:"points_redeemed"`
	Items           []TransactionItem `gorm:"serializer:json;type:text" json:"items"`
	CreatedBy       string            `gorm:"size:36" json:"created_by"`
	CreatedAt       time.Time         `json:"created_at"`
}

func (t *Transaction) BeforeCreate(_ *gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.NewString()
	}
	if t.Kode == "" {
		t.Kode = "TRX-" + time.Now().Format("20060102-150405") + "-" + t.ID[:8]
	}
	return nil
}
