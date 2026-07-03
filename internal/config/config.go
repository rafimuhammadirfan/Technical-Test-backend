package config

import (
	"context"
	"log/slog"
	"net"
	"os"
	"strconv"

	"github.com/go-stomp/stomp/v3"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	AppPort string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	LogLevel  string
	LogFormat string

	RedisHost     string
	RedisPort     string
	RedisPassword string

	ActiveMQHost     string
	ActiveMQPort     string
	ActiveMQUsername string
	ActiveMQPassword string
	ActiveMQQueue    string
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		slog.Warn("Warning: .env file not found or failed to load", slog.Any("error", err))
	}

	return &Config{
		AppPort:          getEnv("APP_PORT", "8080"),
		DBHost:           getEnv("DB_HOST", "localhost"),
		DBPort:           getEnv("DB_PORT", "5432"),
		DBUser:           getEnv("DB_USER", "postgres"),
		DBPassword:       getEnv("DB_PASSWORD", ""),
		DBName:           getEnv("DB_NAME", "skilltest"),
		DBSSLMode:        getEnv("DB_SSL_MODE", "disable"),
		LogLevel:         getEnv("LOG_LEVEL", "info"),
		LogFormat:        getEnv("LOG_FORMAT", "text"),
		RedisHost:        getEnv("REDIS_HOST", "localhost"),
		RedisPort:        getEnv("REDIS_PORT", "6379"),
		RedisPassword:    getEnv("REDIS_PASSWORD", ""),
		ActiveMQHost:     getEnv("ACTIVEMQ_HOST", "localhost"),
		ActiveMQPort:     getEnv("ACTIVEMQ_PORT", "61613"),
		ActiveMQUsername: getEnv("ACTIVEMQ_USER", "admin"),
		ActiveMQPassword: getEnv("ACTIVEMQ_PASSWORD", "admin"),
		ActiveMQQueue:    getEnv("ACTIVEMQ_QUEUE", "product.purchase"),
	}
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

var RedisCtx = context.Background()

func (c *Config) NewRedisClient() *redis.Client {
	redisDB := 0
	if dbStr, exists := os.LookupEnv("REDIS_DB"); exists {
		if val, err := strconv.Atoi(dbStr); err == nil {
			redisDB = val
		}
	}

	addr := c.RedisHost + ":" + c.RedisPort
	slog.Info("Dialing Redis", slog.String("addr", addr), slog.Int("db", redisDB))

	return redis.NewClient(&redis.Options{
		Addr:     addr,
		Password: c.RedisPassword,
		DB:       redisDB,
	})
}

func NewActiveMQ(cfg *Config) (*stomp.Conn, error) {
	conn, err := stomp.Dial(
		"tcp",
		net.JoinHostPort(cfg.ActiveMQHost, cfg.ActiveMQPort),
		stomp.ConnOpt.Login(cfg.ActiveMQUsername, cfg.ActiveMQPassword),
	)

	if err != nil {
		return nil, err
	}

	return conn, nil
}
