package main

import (
	"log"

	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/config"
	"github.com/7bryan/Tugas-Besar-SistemBasisData/backend/internal/router"
)

func main() {
	cfg := config.LoadConfig()
	db := config.ConnectDB(cfg)
	defer db.Close()

	r := router.SetupRouter(db, cfg)

	log.Printf("Server running on http://localhost:%s", cfg.AppPort)
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
