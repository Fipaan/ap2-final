package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	GRPC     GRPCConfig
	Postgres PostgresConfig
	Redis    RedisConfig
	NATS     NATSConfig
	SMTP     SMTPConfig
	JWT      JWTConfig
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
type JWTConfig struct {
	Secret     string
	ExpireHours int
}

func Load() (*Config, error) {
	smtpPort, _ := strconv.Atoi(tryEnv("USER_SMTP_PORT", "587"))
	jwtExpire, _ := strconv.Atoi(tryEnv("USER_JWT_EXPIRE_HOURS", "72"))

	dsn := os.Getenv("USER_POSTGRES_DSN")
	if dsn == "" {
		return nil, fmt.Errorf("USER_POSTGRES_DSN is required")
	}
	secret := os.Getenv("USER_JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("USER_JWT_SECRET is required")
	}

	return &Config{
		GRPC:     GRPCConfig{Port: tryEnv("USER_GRPC_PORT", "50052")},
		Postgres: PostgresConfig{DSN: dsn},
		Redis:    RedisConfig{Addr: tryEnv("USER_REDIS_ADDR", "localhost:6379"), Password: os.Getenv("USER_REDIS_PASSWORD")},
		NATS:     NATSConfig{URL: tryEnv("USER_NATS_URL", "nats://localhost:4222")},
		SMTP: SMTPConfig{
			Host:     tryEnv("USER_SMTP_HOST", "smtp.gmail.com"),
			Port:     smtpPort,
			Username: os.Getenv("USER_SMTP_USERNAME"),
			Password: os.Getenv("USER_SMTP_PASSWORD"),
			From:     os.Getenv("USER_SMTP_FROM"),
			BaseURL:  tryEnv("USER_BASE_URL", "http://localhost:3000"),
		},
		JWT: JWTConfig{Secret: secret, ExpireHours: jwtExpire},
	}, nil
}

func tryEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
