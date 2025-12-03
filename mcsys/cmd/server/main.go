package main

import (
	"log"
	"mcsys/internal/database"
	"mcsys/internal/router"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	db := database.Connect()
	r := router.SetupRouter(db)

	log.Println("Server running on :8080")
	r.Run(":8080")
}
