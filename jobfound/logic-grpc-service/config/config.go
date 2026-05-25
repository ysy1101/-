package config

import (
	"os"
	"sync"
)

type Config struct {
	DBHost       string
	DBPort       string
	DBUser       string
	DBPassword   string
	DBName       string
	JWTSecret    string
	GRPCPort     string
	OSSEndpoint  string
	OSSAccessKey string
	OSSSecretKey string
	OSSBucket    string
	LLMApiKey    string
	LLMBaseURL   string
	LLMModel     string
}

var (
	cfg  *Config
	once sync.Once
)

// Load 返回单例配置（线程安全，仅加载一次）
func Load() *Config {
	once.Do(func() {
		cfg = &Config{
			DBHost:       getEnv("DB_HOST", "localhost"),
			DBPort:       getEnv("DB_PORT", "3306"),
			DBUser:       getEnv("DB_USER", "root"),
			DBPassword:   getEnv("DB_PASSWORD", ""),
			DBName:       getEnv("DB_NAME", "recruitment"),
			JWTSecret:    getEnv("JWT_SECRET", ""),
			GRPCPort:     getEnv("GRPC_PORT", ":50051"),
			OSSEndpoint:  getEnv("OSS_ENDPOINT", ""),
			OSSAccessKey: getEnv("OSS_ACCESS_KEY", ""),
			OSSSecretKey: getEnv("OSS_SECRET_KEY", ""),
			OSSBucket:    getEnv("OSS_BUCKET", ""),
			LLMApiKey:    getEnv("LLM_API_KEY", ""),
			LLMBaseURL:   getEnv("LLM_BASE_URL", "https://api.openai.com/v1"),
			LLMModel:     getEnv("LLM_MODEL", "gpt-3.5-turbo"),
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
