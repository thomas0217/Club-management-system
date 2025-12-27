package database

import (
	"database/sql"
	"embed"
	"fmt"
	"log"
	"mcsys/internal/config"

	_ "github.com/lib/pq"
)

//go:embed schema.sql
var schemaFS embed.FS

func Connect(cfg *config.Config) *sql.DB {
	var dsn string
	if cfg.DatabaseURL != "" {
		dsn = cfg.DatabaseURL
		log.Println("Using DATABASE_URL for database connection")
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

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}

	// Verify connection
	if err := db.Ping(); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}

	// Ensure constraints exist on legacy tables (from GORM)
	EnsureConstraints(db)

	// Run schema creation
	if err := CreateSchema(db); err != nil {
		log.Fatalf("failed to create schema: %v", err)
	}

	Seed(db, cfg.AdminAccount, cfg.AdminPassword)

	return db
}

// EnsureConstraints adds missing UNIQUE constraints to tables created by GORM
func EnsureConstraints(db *sql.DB) {
	constraints := []struct {
		table      string
		constraint string
		sql        string
	}{
		{
			table:      "roles",
			constraint: "roles_name_key",
			sql:        "ALTER TABLE roles ADD CONSTRAINT roles_name_key UNIQUE (name)",
		},
		{
			table:      "permissions",
			constraint: "permissions_target_action_key",
			sql:        "ALTER TABLE permissions ADD CONSTRAINT permissions_target_action_key UNIQUE (target, action)",
		},
	}

	for _, c := range constraints {
		// Check if constraint already exists
		var exists bool
		err := db.QueryRow(`
			SELECT EXISTS (
				SELECT 1 FROM pg_constraint 
				WHERE conname = $1
			)
		`, c.constraint).Scan(&exists)

		if err != nil {
			log.Printf("Error checking constraint %s: %v", c.constraint, err)
			continue
		}

		if !exists {
			_, err = db.Exec(c.sql)
			if err != nil {
				log.Printf("Warning: Could not add constraint %s: %v", c.constraint, err)
			} else {
				log.Printf("Added constraint %s to table %s", c.constraint, c.table)
			}
		}
	}
}

func CreateSchema(db *sql.DB) error {
	schema, err := schemaFS.ReadFile("schema.sql")
	if err != nil {
		return fmt.Errorf("failed to read schema.sql: %w", err)
	}

	_, err = db.Exec(string(schema))
	if err != nil {
		return fmt.Errorf("failed to execute schema: %w", err)
	}

	log.Println("Database schema created/verified successfully")
	return nil
}
