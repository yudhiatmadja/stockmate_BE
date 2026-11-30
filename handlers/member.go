package handlers

import (
	"strings"

	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"
	"stockmate-backend/utils"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type memberInput struct {
	Nama    string `json:"nama"`
	Name    string `json:"name"`
	Telepon string `json:"telepon"`
	Phone   string `json:"phone"`
	Plafon  int64  `json:"plafon"`
	Limit   int64  `json:"limit"`
}

func (in memberInput) plafonValue() int64 {
	if in.Plafon != 0 {
		return in.Plafon
	}
	return in.Limit
}

// outstandingDebt sums unpaid receivables of a member. Use tx when inside transaction.
func outstandingDebt(tx *gorm.DB, tenantID, memberID string) int64 {
	type sum struct {
		Sisa int64
	}
	var s sum
	tx.Model(&models.Receivable{}).Where("tenant_id = ? AND member_id = ? AND status != ?", tenantID, memberID, "paid").Select("COALESCE(SUM(sisa),0) as sisa").Scan(&s)
	return s.Sisa
}

// fillDebt annotates members with current outstanding debt.
func fillDebt(tenantID string, items []models.Member) []models.Member {
	for i := range items {
		items[i].SisaUtang = outstandingDebt(config.DB, tenantID, items[i].ID)
	}
	return items
}

// ListMembers lists loyalty members with optional search.
func ListMembers(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.Member
	q := config.DB.Where("tenant_id = ?", tenantID).Order("nama ASC")
	if s := c.Query("search"); s != "" {
		like := "%" + s + "%"
		q = q.Where("nama LIKE ? OR telepon LIKE ?", like, like)
	}
	if err := q.Limit(200).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, fillDebt(tenantID, items))
}

// CreateMember registers a loyalty member. Phone unique per tenant when set.
func CreateMember(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var in memberInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	nama := in.Nama
	if nama == "" {
		nama = in.Name
	}
	telepon := strings.TrimSpace(in.Telepon)
	if telepon == "" {
		telepon = strings.TrimSpace(in.Phone)
	}
	if nama == "" {
		utils.Error(c, 400, "nama member wajib diisi")
		return
	}
	if telepon != "" {
		var dup models.Member
		if err := config.DB.Where("tenant_id = ? AND telepon = ?", tenantID, telepon).First(&dup).Error; err == nil {
			utils.Error(c, 409, "nomor telepon sudah terdaftar")
			return
		}
	}
	m := models.Member{TenantID: tenantID, Nama: nama, Telepon: telepon, Plafon: in.plafonValue()}
	if err := config.DB.Create(&m).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, middleware.UserID(c), "create", "member", m.ID, "Daftar member "+m.Nama)
	utils.Created(c, gin.H{
		"member":        m,
		"earn_per":      config.App.PointsEarnPer,
		"point_value":   config.App.PointsRpValue,
		"earn_preview":  "1 poin tiap Rp" + utils.Itoa(int(config.App.PointsEarnPer)),
	})
}

// UpdateMember updates member name or phone.
func UpdateMember(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var m models.Member
	if err := config.DB.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&m).Error; err != nil {
		utils.Error(c, 404, "member not found")
		return
	}
	var in memberInput
	if err := c.ShouldBindJSON(&in); err != nil {
		utils.Error(c, 400, err.Error())
		return
	}
	if in.Nama != "" {
		m.Nama = in.Nama
	} else if in.Name != "" {
		m.Nama = in.Name
	}
	tel := strings.TrimSpace(in.Telepon)
	if tel == "" {
		tel = strings.TrimSpace(in.Phone)
	}
	if tel != "" && tel != m.Telepon {
		var dup models.Member
		if err := config.DB.Where("tenant_id = ? AND telepon = ?", tenantID, tel).First(&dup).Error; err == nil {
			utils.Error(c, 409, "nomor telepon sudah terdaftar")
			return
		}
		m.Telepon = tel
	}
	if in.Plafon != 0 || in.Limit != 0 {
		newPlafon := in.plafonValue()
		if newPlafon > 0 && outstandingDebt(config.DB, tenantID, m.ID) > newPlafon {
			utils.Error(c, 400, "plafon di bawah sisa utang berjalan")
			return
		}
		m.Plafon = newPlafon
	}
	if err := config.DB.Save(&m).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, middleware.UserID(c), "update", "member", m.ID, "Ubah member "+m.Nama)
	utils.Success(c, m)
}

// DeleteMember removes a member.
func DeleteMember(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var m models.Member
	if err := config.DB.Where("id = ? AND tenant_id = ?", c.Param("id"), tenantID).First(&m).Error; err != nil {
		utils.Error(c, 404, "member not found")
		return
	}
	if err := config.DB.Delete(&m).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	logAudit(tenantID, middleware.UserID(c), "delete", "member", m.ID, "Hapus member "+m.Nama)
	utils.Success(c, gin.H{"deleted": true})
}

// MemberPurchases lists transactions of one member.
func MemberPurchases(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	var items []models.Transaction
	if err := config.DB.Where("tenant_id = ? AND member_id = ?", tenantID, c.Param("id")).Order("created_at DESC").Limit(100).Find(&items).Error; err != nil {
		utils.Error(c, 500, err.Error())
		return
	}
	utils.Success(c, items)
}
