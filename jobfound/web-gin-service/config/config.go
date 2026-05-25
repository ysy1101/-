package config

import (
	"os"
	"sync"
)

type Config struct {
	ServerPort string
	GRPCAddr   string
	JWTSecret  string
}

var (
	cfg  *Config
	once sync.Once
)

func Load() *Config {
	once.Do(func() {
		cfg = &Config{
			ServerPort: getEnv("SERVER_PORT", ":8080"),
			GRPCAddr:   getEnv("GRPC_ADDR", "localhost:50051"),
			JWTSecret:  getEnv("JWT_SECRET", ""),
		}
	})
	return cfg
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
