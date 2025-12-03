package main

import (
	"log"
	"mcsys/internal/config"
	"mcsys/internal/database"
	"mcsys/internal/router"
)

func main() {
	cfg := config.Load()

	db := database.Connect(cfg.Database)
	r := router.SetupRouter(db, cfg)

	log.Println("Server running on :" + cfg.ServerPort)
	r.Run(":" + cfg.ServerPort)
}
