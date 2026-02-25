package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	SabyLogin        string
	SabyPassword     string
	SabyAPIURL       string
	ServerPort       string
	CacheTTLProducts int // seconds
	CacheTTLStock    int // seconds
	CORSOrigin       string
	MockMode         bool // when true, serve test data without calling СБИС
}

// Load reads configuration from .env file and environment variables.
func Load() (*Config, error) {
	// Load .env file if it exists (ignore error in production)
	_ = godotenv.Load()

	productsTTL, _ := strconv.Atoi(getEnv("CACHE_TTL_PRODUCTS", "300"))
	stockTTL, _ := strconv.Atoi(getEnv("CACHE_TTL_STOCK", "60"))

	return &Config{
		SabyLogin:        getEnv("SABY_LOGIN", ""),
		SabyPassword:     getEnv("SABY_PASSWORD", ""),
		SabyAPIURL:       getEnv("SABY_API_URL", "https://online.sbis.ru"),
		ServerPort:       getEnv("SERVER_PORT", "8080"),
		CacheTTLProducts: productsTTL,
		CacheTTLStock:    stockTTL,
		CORSOrigin:       getEnv("CORS_ORIGIN", "http://localhost:5173"),
		MockMode:         getEnv("MOCK_MODE", "") == "true",
	}, nil
}

func getEnv(key, defaultValue string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultValue
}
