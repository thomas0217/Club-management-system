package database

import (
	"fmt"
	"log"
	"mcsys/internal/config"
	"mcsys/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func Connect(cfg *config.Config) *gorm.DB {
	var dsn string
	if cfg.DatabaseURL != "" {
		// If full URL provided (postgresql://...), use it directly
		dsn = cfg.DatabaseURL
	} else {
		dsn = fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
			cfg.Database.Host,
			cfg.Database.User,
			cfg.Database.Password,
			cfg.Database.Name,
			cfg.Database.Port,
			cfg.Database.SSLMode,
		)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	if err := db.AutoMigrate(
		&models.User{},
		&models.Role{},
		&models.Permission{},
		&models.PermissionRole{},
		&models.Team{},
		&models.TeamUser{},
		&models.Event{},
		&models.Transaction{},
		&models.Reimbursement{},
		&models.Receipt{},
	); err != nil {
		log.Fatalf("AutoMigrate failed: %v", err)
	}

	Seed(db, cfg.AdminAccount, cfg.AdminPassword)

	return db
}
