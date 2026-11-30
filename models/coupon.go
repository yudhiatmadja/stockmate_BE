package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// Coupon is a scheduled promo voucher. Tipe: percent | rp.
// Berlaku bila aktif, dalam rentang Mulai dan Selesai, kuota tersisa,
// dan belanja memenuhi MinBelanja. MaxDiskon caps percent discount.
type Coupon struct {
	ID         string     `gorm:"primaryKey;size:36" json:"id"`
	TenantID   string     `gorm:"size:36;not null;index" json:"tenant_id"`
	Kode       string     `gorm:"size:50;not null;index" json:"kode"`
	Nama       string     `gorm:"size:255" json:"nama"`
	Tipe       string     `gorm:"size:20;default:rp" json:"tipe"`
	Nilai      int64      `gorm:"default:0" json:"nilai"`
	MinBelanja int64      `gorm:"default:0" json:"min_belanja"`
	MaxDiskon  int64      `gorm:"default:0" json:"max_diskon"`
	Mulai      *time.Time `json:"mulai"`
	Selesai    *time.Time `json:"selesai"`
	Kuota      int        `gorm:"default:0" json:"kuota"`
	Terpakai   int        `gorm:"default:0" json:"terpakai"`
	Aktif      bool       `gorm:"default:true" json:"aktif"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (c *Coupon) BeforeCreate(_ *gorm.DB) error {
	if c.ID == "" {
		c.ID = uuid.NewString()
	}
	return nil
}

// Validate checks schedule, quota, and minimum spend, returning discount for amount.
func (c *Coupon) Validate(amount int64) (int64, string) {
	now := time.Now()
	if !c.Aktif {
		return 0, "kupon tidak aktif"
	}
	if c.Mulai != nil && now.Before(*c.Mulai) {
		return 0, "kupon belum berlaku"
	}
	if c.Selesai != nil && now.After(*c.Selesai) {
		return 0, "kupon sudah kedaluwarsa"
	}
	if c.Kuota > 0 && c.Terpakai >= c.Kuota {
		return 0, "kuota kupon habis"
	}
	if amount < c.MinBelanja {
		return 0, "belanja belum capai minimum kupon"
	}
	var disc int64
	if c.Tipe == "percent" {
		disc = amount * c.Nilai / 100
		if c.MaxDiskon > 0 && disc > c.MaxDiskon {
			disc = c.MaxDiskon
		}
	} else {
		disc = c.Nilai
	}
	if disc > amount {
		disc = amount
	}
	return disc, ""
}
