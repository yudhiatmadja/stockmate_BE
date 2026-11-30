package config

import (
	"log"

	"stockmate-backend/models"

	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// DB is the global GORM handle.
var DB *gorm.DB

// Connect opens Postgres when DATABASE_URL is set, otherwise SQLite stockmate.db,
// then runs AutoMigrate for all models.
func Connect() {
	var err error
	if App.DatabaseURL != "" {
		DB, err = gorm.Open(postgres.Open(App.DatabaseURL), &gorm.Config{})
		if err != nil {
			log.Fatalf("failed to connect postgres: %v", err)
		}
		log.Println("connected to postgres")
	} else {
		DB, err = gorm.Open(sqlite.Open("stockmate.db"), &gorm.Config{})
		if err != nil {
			log.Fatalf("failed to connect sqlite: %v", err)
		}
		log.Println("connected to sqlite (stockmate.db)")
	}

	if err := DB.AutoMigrate(
		&models.Tenant{},
		&models.User{},
		&models.Branch{},
		&models.Device{},
		&models.AuditLog{},
		&models.Coupon{},
		&models.SaleReturn{},
		&models.Receivable{},
		&models.ReceivablePayment{},
		&models.Member{},
		&models.Product{},
		&models.StockMovement{},
		&models.Supplier{},
		&models.Purchase{},
		&models.Transaction{},
		&models.Subscription{},
		&models.Feedback{},
	); err != nil {
		log.Fatalf("automigrate failed: %v", err)
	}
}
