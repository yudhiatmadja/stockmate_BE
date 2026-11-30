package handlers

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"time"

	"stockmate-backend/config"
	"stockmate-backend/middleware"
	"stockmate-backend/models"

	"github.com/gin-gonic/gin"
	"github.com/jung-kurt/gofpdf/v2"
	"github.com/xuri/excelize/v2"
)

// ExportReport exports sales report. Pro and trial only. Format: csv | xlsx | pdf.
func ExportReport(c *gin.Context) {
	tenantID := middleware.TenantID(c)
	format := c.DefaultQuery("format", "csv")
	branchID := c.Query("branch_id")

	var tenant models.Tenant
	if err := config.DB.Where("id = ?", tenantID).First(&tenant).Error; err != nil {
		c.JSON(404, gin.H{"success": false, "message": "tenant not found"})
		return
	}
	if !tenant.IsPro() {
		c.JSON(402, gin.H{"success": false, "message": "export khusus trial dan pro, upgrade untuk buka akses"})
		return
	}

	writeReport(c, tenant, format, branchID)
}

// AdminExportReport lets admin download any tenant report. Query: tenant_id required.
func AdminExportReport(c *gin.Context) {
	tenantID := c.Query("tenant_id")
	if tenantID == "" {
		c.JSON(400, gin.H{"success": false, "message": "tenant_id wajib diisi"})
		return
	}
	var tenant models.Tenant
	if err := config.DB.Where("id = ?", tenantID).First(&tenant).Error; err != nil {
		c.JSON(404, gin.H{"success": false, "message": "tenant not found"})
		return
	}
	writeReport(c, tenant, c.DefaultQuery("format", "csv"), c.Query("branch_id"))
}

func writeReport(c *gin.Context, tenant models.Tenant, format, branchID string) {
	tenantID := tenant.ID

	trxQ := config.DB.Where("tenant_id = ?", tenantID).Order("created_at DESC")
	if branchID != "" {
		trxQ = trxQ.Where("branch_id = ? OR branch_id = ''", branchID)
	}
	var trxs []models.Transaction
	if err := trxQ.Limit(500).Find(&trxs).Error; err != nil {
		c.JSON(500, gin.H{"success": false, "message": err.Error()})
		return
	}
	var products []models.Product
	pq := config.DB.Where("tenant_id = ?", tenantID).Order("nama ASC")
	if branchID != "" {
		pq = pq.Where("branch_id = ? OR branch_id = ''", branchID)
	}
	pq.Find(&products)

	filename := fmt.Sprintf("stockmate-%s-%s", tenant.NamaToko, time.Now().Format("20060102"))

	switch format {
	case "xlsx":
		f := excelize.NewFile()
		sheet := "Laporan"
		f.SetSheetName("Sheet1", sheet)
		headers := []string{"Tanggal", "Kode", "Subtotal", "Diskon", "Total", "Profit", "Items"}
		for i, h := range headers {
			cell, _ := excelize.CoordinatesToCellName(i+1, 1)
			f.SetCellValue(sheet, cell, h)
		}
		for r, t := range trxs {
			row := r + 2
			f.SetCellValue(sheet, fmt.Sprintf("A%d", row), t.CreatedAt.Format("2006-01-02 15:04"))
			f.SetCellValue(sheet, fmt.Sprintf("B%d", row), t.Kode)
			f.SetCellValue(sheet, fmt.Sprintf("C%d", row), t.Subtotal)
			f.SetCellValue(sheet, fmt.Sprintf("D%d", row), t.DiscountRp)
			f.SetCellValue(sheet, fmt.Sprintf("E%d", row), t.Total)
			f.SetCellValue(sheet, fmt.Sprintf("F%d", row), t.Profit)
			totalQty := 0
			for _, it := range t.Items {
				totalQty += it.Qty
			}
			f.SetCellValue(sheet, fmt.Sprintf("G%d", row), totalQty)
		}
		var buf bytes.Buffer
		if err := f.Write(&buf); err != nil {
			c.JSON(500, gin.H{"success": false, "message": err.Error()})
			return
		}
		c.Header("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		c.Header("Content-Disposition", "attachment; filename="+filename+".xlsx")
		c.Data(200, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", buf.Bytes())
	case "pdf":
		pdf := gofpdf.New("P", "mm", "A4", "")
		pdf.AddPage()
		pdf.SetFont("Arial", "B", 14)
		pdf.Cell(0, 10, "StockMate Laporan "+tenant.NamaToko)
		pdf.Ln(12)
		pdf.SetFont("Arial", "", 10)
		pdf.Cell(0, 8, "Tanggal: "+time.Now().Format("2006-01-02 15:04"))
		pdf.Ln(10)
		pdf.SetFont("Arial", "B", 10)
		pdf.CellFormat(50, 8, "Tanggal", "1", 0, "", false, 0, "")
		pdf.CellFormat(45, 8, "Kode", "1", 0, "", false, 0, "")
		pdf.CellFormat(40, 8, "Total", "1", 0, "", false, 0, "")
		pdf.CellFormat(40, 8, "Profit", "1", 0, "", false, 0, "")
		pdf.Ln(-1)
		pdf.SetFont("Arial", "", 9)
		var total, profit int64
		for _, t := range trxs {
			total += t.Total
			profit += t.Profit
			pdf.CellFormat(50, 7, t.CreatedAt.Format("2006-01-02 15:04"), "1", 0, "", false, 0, "")
			pdf.CellFormat(45, 7, t.Kode, "1", 0, "", false, 0, "")
			pdf.CellFormat(40, 7, fmt.Sprintf("%d", t.Total), "1", 0, "", false, 0, "")
			pdf.CellFormat(40, 7, fmt.Sprintf("%d", t.Profit), "1", 0, "", false, 0, "")
			pdf.Ln(-1)
		}
		pdf.Ln(4)
		pdf.SetFont("Arial", "B", 10)
		pdf.Cell(0, 8, fmt.Sprintf("Total omzet: %d | Total profit: %d | Transaksi: %d", total, profit, len(trxs)))
		var buf bytes.Buffer
		if err := pdf.Output(&buf); err != nil {
			c.JSON(500, gin.H{"success": false, "message": err.Error()})
			return
		}
		c.Header("Content-Type", "application/pdf")
		c.Header("Content-Disposition", "attachment; filename="+filename+".pdf")
		c.Data(200, "application/pdf", buf.Bytes())
	default:
		var buf bytes.Buffer
		w := csv.NewWriter(&buf)
		_ = w.Write([]string{"tanggal", "kode", "subtotal", "diskon", "total", "profit", "qty_items"})
		for _, t := range trxs {
			totalQty := 0
			for _, it := range t.Items {
				totalQty += it.Qty
			}
			_ = w.Write([]string{
				t.CreatedAt.Format("2006-01-02 15:04"),
				t.Kode,
				fmt.Sprintf("%d", t.Subtotal),
				fmt.Sprintf("%d", t.DiscountRp),
				fmt.Sprintf("%d", t.Total),
				fmt.Sprintf("%d", t.Profit),
				fmt.Sprintf("%d", totalQty),
			})
		}
		w.Flush()
		c.Header("Content-Type", "text/csv")
		c.Header("Content-Disposition", "attachment; filename="+filename+".csv")
		c.Data(200, "text/csv", buf.Bytes())
	}
}
