package main

import (
	"log"
	"log/slog"

	"Skilltest_erajaya/internal/config"
	"Skilltest_erajaya/internal/db"
	"Skilltest_erajaya/internal/logger"
	"Skilltest_erajaya/internal/router"
)

func main() {
	logger.InitLogger()
	cfg := config.LoadConfig()
	pool, err := db.ConnectDB(cfg)

	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer pool.Close()

	client := cfg.NewRedisClient()
	if err := client.Ping(config.RedisCtx).Err(); err != nil {
		log.Fatal(err)
	}

	slog.Info("Redis Connected")

	r := router.SetupRouter(cfg, pool)

	slog.Info("🚀 Server running", slog.String("port", cfg.AppPort))
	if err := r.Run(":" + cfg.AppPort); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
