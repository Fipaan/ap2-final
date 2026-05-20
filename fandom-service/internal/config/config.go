package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	GRPC     GRPCConfig
	Postgres PostgresConfig
	Redis    RedisConfig
	NATS     NATSConfig
	SMTP     SMTPConfig
}

type GRPCConfig struct {
	Port string
}

type PostgresConfig struct {
	DSN string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type NATSConfig struct {
	URL string
}

type SMTPConfig struct {
	Host     string
	Port     int
	Username string
	Password string
	From     string
	BaseURL  string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	redisDB, _ := strconv.Atoi(getEnv("FANDOM_REDIS_DB", "0"))
	smtpPort, _ := strconv.Atoi(getEnv("FANDOM_SMTP_PORT", "587"))

	cfg := &Config{
		GRPC: GRPCConfig{
			Port: getEnv("FANDOM_GRPC_PORT", "50051"),
		},
		Postgres: PostgresConfig{
			DSN: getEnv("FANDOM_POSTGRES_DSN", ""),
		},
		Redis: RedisConfig{
			Addr:     getEnv("FANDOM_REDIS_ADDR", "localhost:6379"),
			Password: getEnv("FANDOM_REDIS_PASSWORD", ""),
			DB:       redisDB,
		},
		NATS: NATSConfig{
			URL: getEnv("FANDOM_NATS_URL", "nats://localhost:4222"),
		},
		SMTP: SMTPConfig{
			Host:     getEnv("FANDOM_SMTP_HOST", "smtp.gmail.com"),
			Port:     smtpPort,
			Username: getEnv("FANDOM_SMTP_USERNAME", ""),
			Password: getEnv("FANDOM_SMTP_PASSWORD", ""),
			From:     getEnv("FANDOM_SMTP_FROM", ""),
			BaseURL:  getEnv("FANDOM_BASE_URL", "http://localhost:3000"),
		},
	}

	if cfg.Postgres.DSN == "" {
		return nil, fmt.Errorf("FANDOM_POSTGRES_DSN is required")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
