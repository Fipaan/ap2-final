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
	JWT      JWTConfig
}

type GRPCConfig     struct{ Port string }
type PostgresConfig struct{ DSN string }
type RedisConfig    struct{ Addr, Password string; DB int }
type NATSConfig     struct{ URL string }
type JWTConfig      struct{ Secret string; ExpireHours int }

func Load() (*Config, error) {
	dsn := os.Getenv("ADMIN_POSTGRES_DSN")
	if dsn == "" {
		return nil, fmt.Errorf("ADMIN_POSTGRES_DSN is required")
	}
	secret := os.Getenv("ADMIN_JWT_SECRET")
	if secret == "" {
		return nil, fmt.Errorf("ADMIN_JWT_SECRET is required")
	}
	expireH, _ := strconv.Atoi(tryEnv("ADMIN_JWT_EXPIRE_HOURS", "72"))

	return &Config{
		GRPC:     GRPCConfig{Port: tryEnv("ADMIN_GRPC_PORT", "50053")},
		Postgres: PostgresConfig{DSN: dsn},
		Redis:    RedisConfig{Addr: tryEnv("ADMIN_REDIS_ADDR", "localhost:6379"), Password: os.Getenv("ADMIN_REDIS_PASSWORD")},
		NATS:     NATSConfig{URL: tryEnv("ADMIN_NATS_URL", "nats://localhost:4222")},
		JWT:      JWTConfig{Secret: secret, ExpireHours: expireH},
	}, nil
}

func tryEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
