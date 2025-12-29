package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerPort    string
	Database      DatabaseConfig
	DatabaseURL   string
	JWTSecret     string
	AdminAccount  string
	AdminPassword string
	ReimTypes     []string
	UploadDir     string
	MaxFileSizeMB int64
}

type DatabaseConfig struct {
	Host     string
	User     string
	Password string
	Name     string
	Port     string
	SSLMode  string
}

func Load() *Config {
	loadEnv()

	cfg := &Config{
		ServerPort:  getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", ""),
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", ""),
			User:     getEnv("DB_USER", ""),
			Password: getEnv("DB_PASS", ""),
			Name:     getEnv("DB_NAME", ""),
			Port:     getEnv("DB_PORT", ""),
			SSLMode:  getEnv("DB_SSLMODE", ""),
		},
		JWTSecret:     getEnv("JWT_SECRET", "your_jwt_secret_key"),
		AdminAccount:  getEnv("ADMIN_ACCOUNT", "admin"),
		AdminPassword: getEnv("ADMIN_PASSWORD", "admin123"),
		ReimTypes:     []string{"Alcohol", "Ice", "Food", "Transport", "Equipment", "Other"},
		UploadDir:     getEnv("UPLOAD_DIR", "./uploads/receipts"),
		MaxFileSizeMB: 10,
	}

	if cfg.DatabaseURL == "" && (cfg.Database.Host == "" || cfg.Database.User == "" || cfg.Database.Password == "" || cfg.Database.Name == "" || cfg.Database.Port == "") {
		log.Fatal("database configuration missing: set DATABASE_URL or DB_* in .env or environment")
	}

	return cfg
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func loadEnv() {
	envPaths := []string{".env", "../.env", "../../.env", "mcsys/.env", "../mcsys/.env"}
	for _, p := range envPaths {
		if err := godotenv.Overload(p); err == nil {
			log.Printf("Loaded env from %s", p)
			return
		}
	}
	log.Println("No .env file found via known paths; reading from OS environment variables")
}
