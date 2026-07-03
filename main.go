package main

import (
	"log"

	"Skilltest_erajaya/internal/config"
	"Skilltest_erajaya/internal/db"
	"Skilltest_erajaya/internal/router"
)

func main() {
	cfg := config.LoadConfig()
	pool, err := db.ConnectDB(cfg)

	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	r := router.SetupRouter(cfg, pool)

	log.Println("🚀 Server running on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
