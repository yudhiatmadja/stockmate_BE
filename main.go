package main

import (
	"log"
	"time"

	"stockmate-backend/config"
	"stockmate-backend/jobs"
	"stockmate-backend/middleware"
	"stockmate-backend/routes"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	config.Load()
	config.Connect()

	// Background jobs: trial 14 hari auto downgrade ke free, reminder H-3, plus notif stok menipis.
	jobs.StartExpiryJob(time.Hour)
	jobs.StartReminderJob(24 * time.Hour)
	jobs.StartDigestJob(7 * 24 * time.Hour)
	jobs.StartLowStockJob(6 * time.Hour)
	// Jalankan sekali saat start agar status langsung akurat.
	jobs.RunExpiryOnce()
	jobs.RunReminderOnce()
	jobs.RunReceivableReminderOnce()

	r := gin.Default()
	r.Use(middleware.CORS())
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	routes.Setup(r)

	addr := ":" + config.App.Port
	log.Printf("StockMate backend listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
