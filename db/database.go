package db

import (
	"context"
	"fmt"
	"pgx"

	"github.com/docker/docker/libnetwork/config"
)

func ConnectDB(cfg *config.Config) (*pgx.Conn, error) {
	connStr := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode)
	return pgx.Connect(context.Background(), connStr)
}
