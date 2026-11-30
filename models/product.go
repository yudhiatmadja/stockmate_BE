package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Product belongs to a tenant. Barcode is unique per tenant for scanner support
// (enforced in handlers when non-empty, to allow empty SKU/barcode).
// BranchID empty means pusat, otherwise filtered per cabang.
// Multi harga: HargaGrosir applies when qty >= MinGrosir.
// Promo: PromoHarga applies when now is within PromoMulai and PromoSampai.
type Product struct {
	ID          string     `gorm:"primaryKey;size:36" json:"id"`
	TenantID    string     `gorm:"size:36;not null;index" json:"tenant_id"`
	BranchID    string     `gorm:"size:36;index" json:"branch_id"`
	Nama        string     `gorm:"size:255;not null" json:"nama"`
	SKU         string     `gorm:"size:100;index" json:"sku"`
	Barcode     string     `gorm:"size:100;index" json:"barcode"`
	Kategori    string     `gorm:"size:100;index" json:"kategori"`
	HargaBeli   int64      `gorm:"default:0" json:"harga_beli"`
	HargaJual   int64      `gorm:"default:0" json:"harga_jual"`
	HargaGrosir int64      `gorm:"default:0" json:"harga_grosir"`
	MinGrosir   int        `gorm:"default:0" json:"min_grosir"`
	PromoHarga  int64      `gorm:"default:0" json:"promo_harga"`
	PromoMulai  *time.Time `json:"promo_mulai"`
	PromoSampai *time.Time `json:"promo_sampai"`
	IsFavorit   bool       `gorm:"default:false;index" json:"is_favorit"`
	Stok        int        `gorm:"default:0" json:"stok"`
	StokMin     int        `gorm:"default:0" json:"stok_min"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (p *Product) BeforeCreate(_ *gorm.DB) error {
	if p.ID == "" {
		p.ID = uuid.NewString()
	}
	return nil
}

// EffectivePrice returns the selling price for a qty and the tier name.
// Priority: active promo, then grosir tier, then normal.
func (p *Product) EffectivePrice(qty int) (int64, string) {
	now := time.Now()
	if p.PromoHarga > 0 && p.PromoMulai != nil && p.PromoSampai != nil {
		if !now.Before(*p.PromoMulai) && !now.After(*p.PromoSampai) {
			return p.PromoHarga, "promo"
		}
	}
	if p.HargaGrosir > 0 && p.MinGrosir > 0 && qty >= p.MinGrosir {
		return p.HargaGrosir, "grosir"
	}
	return p.HargaJual, "normal"
}
