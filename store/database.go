package store

import (
	"fmt"
	"log"
	"os"

	"github.com/DanielFillol/patinhas/models"
	"github.com/joho/godotenv"
	"gorm.io/gorm"
)

var db *gorm.DB

func SetDatabase() (*gorm.DB, error) {
	// Load environment variables from .env file
	err := godotenv.Load()
	if err != nil {
		return nil, fmt.Errorf("error loading .env file: %v", err)
	}

	dbUsername := os.Getenv("USER")
	dbPassword := os.Getenv("PASSWORD")
	dbName := os.Getenv("DBNAME")
	dbHost := os.Getenv("HOST")
	dbSSL := os.Getenv("SSL")
	dbPort := os.Getenv("PORT")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s sslmode=%s port=%s", dbHost, dbUsername, dbPassword, dbName, dbSSL, dbPort)

	if err := ensureAndMigratePostgres(dsn, func(gdb *gorm.DB) error {
		return gdb.AutoMigrate(
			&models.DiscountType{}, &models.AmountPackaging{}, &models.PricingModel{}, &models.Packaging{}, &models.MaterialKind{},
			&models.ServiceType{}, &models.BillingDeadline{}, &models.ClientType{}, &models.BillingComposition{},
			&models.AddressZone{}, &models.FreightMatrix{},
			&models.Client{}, &models.ClientContact{}, &models.Establishment{}, &models.Contract{}, &models.Service{}, &models.ServiceAgreement{},
			&models.BusinessCalendar{}, &models.BillingRule{},
			&models.Collection{}, &models.Weighing{},
			&models.Pricing{}, &models.Discount{}, &models.DiscountAssignment{},
			&models.Transaction{},
			&models.Order{}, &models.OrderItem{},
			&models.Receivable{}, &models.CreditNote{},
			&models.IntegrationEvent{}, &models.IntegrationMapping{}, &models.AuditTrail{},
		)
	}, applyDBConstraints); err != nil {
		log.Printf("db open: %v", err)
		return nil, err
	}

	// AutoMigrate all tables
	if err := db.AutoMigrate(); err != nil {
		log.Printf("migrate: %v", err)
		return nil, err
	}

	// Índices / unicidades extras (exemplo)
	err = db.SetupJoinTable(&models.Order{}, "OrderItems", &models.OrderItem{}) // safe no-op
	if err != nil {
		log.Printf("setup join table: %v", err)
		return nil, err
	}

	return db, nil
}
