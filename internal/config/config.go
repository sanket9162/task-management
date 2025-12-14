package config

import (
	"log"
	"os"
	"strconv"
	"task-managements-system/internal/utils"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Domain string
	Port   int
	DB     struct {
		DSN          string
		MaxOpenConns int
		MaxIdleConns int
		MaxIdleTime  time.Duration
	}
	Auth utils.Auth
}

func LoadConfig() *Config {
	var cfg Config

	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file")
	}

	// Database setting
	cfg.Port = getEnvAsInt("PORT", 8080)
	cfg.DB.DSN = os.Getenv("DSN")
	cfg.DB.MaxOpenConns = getEnvAsInt("MAXOPENCONNS", 25)
	cfg.DB.MaxIdleConns = getEnvAsInt("MAXIDLECONNS", 25)
	cfg.DB.MaxIdleTime = getEnvAsDuration("MAXIDLETIME", 5*time.Minute)

	// Auth Configuration
	cfg.Auth = utils.Auth{
		Issuer: os.Getenv("JWTISSUER"),
		Audience: os.Getenv("JWTAUDIENCE"),
		Secret: os.Getenv("JWTSECRET"),
		TokenExpiry: time.Minute * 15,
		RefreshExpiry: time.Hour * 24,
		CookieDomain: os.Getenv("COOKIEDOMAIN"),
		CookiePath: "/",
		CookieName: "refresh_token",

	}
	cfg.Domain = os.Getenv("DOMAIN")

	return &cfg
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := strconv.Atoi(valueStr)
	if err != nil {
		log.Printf("Invalid integer for %s: %s, using default: %d", key, valueStr, defaultValue)
		return defaultValue
	}

	return value
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	value, err := time.ParseDuration(valueStr)
	if err != nil {
		log.Printf("Invalid MaxIdleTime for %s: %s using default: %d", key, valueStr, defaultValue)
		return defaultValue
	}

	return value
}
