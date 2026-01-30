package config

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	// Server
	Port string `env:"PORT" default:"8080"`

	// Database
	DatabaseURL string `env:"DBURL" required:"true"`

	// JWT
	JWTAccessSecret  string        `env:"JWT_ACCESS_SECRET" required:"true"`
	JWTRefreshSecret string        `env:"JWT_REFRESH_SECRET" required:"true"`
	ExpiresIn        time.Duration `env:"EXPIRES_IN" default:"24h"`
	RefreshExpiresIn time.Duration `env:"REFRESH_EXPIRES_IN" default:"720h"`

	// Security
	BcryptSaltRounds int `env:"BCRYPT_SALT_ROUNDS" default:"12"`

	// Email
	NodeMailerEmail    string `env:"NODEMAILER_EMAIL"`
	NodeMailerPassword string `env:"NODEMAILER_PASSWORD"`
}

func Load() (*Config, error) {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: Could not load .env file")
	}

	cfg := &Config{
		Port:               getEnv("PORT", "8080"),
		DatabaseURL:        getEnv("DBURL", ""),
		JWTAccessSecret:    getEnv("JWT_ACCESS_SECRET", ""),
		JWTRefreshSecret:   getEnv("JWT_REFRESH_SECRET", ""),
		BcryptSaltRounds:   getEnvInt("BCRYPT_SALT_ROUNDS", 12),
		NodeMailerEmail:    getEnv("NODEMAILER_EMAIL", ""),
		NodeMailerPassword: getEnv("NODEMAILER_PASSWORD", ""),
	}

	// Parse durations
	if expiresIn := os.Getenv("EXPIRES_IN"); expiresIn != "" {
		duration, err := parseDuration(expiresIn)
		if err == nil {
			cfg.ExpiresIn = duration
		} else {
			log.Printf("Warning: Invalid EXPIRES_IN format '%s', using default 24h. Error: %v", expiresIn, err)
			cfg.ExpiresIn = 24 * time.Hour
		}
	} else {
		cfg.ExpiresIn = 24 * time.Hour
	}

	if refreshExpiresIn := os.Getenv("REFRESH_EXPIRES_IN"); refreshExpiresIn != "" {
		duration, err := parseDuration(refreshExpiresIn)
		if err == nil {
			cfg.RefreshExpiresIn = duration
		} else {
			log.Printf("Warning: Invalid REFRESH_EXPIRES_IN format '%s', using default 720h. Error: %v", refreshExpiresIn, err)
			cfg.RefreshExpiresIn = 30 * 24 * time.Hour
		}
	} else {
		cfg.RefreshExpiresIn = 30 * 24 * time.Hour
	}

	// Validate required fields
	if cfg.DatabaseURL == "" {
		log.Fatal("DBURL environment variable is required")
	}
	if cfg.JWTAccessSecret == "" {
		log.Fatal("JWT_ACCESS_SECRET environment variable is required")
	}
	if cfg.JWTRefreshSecret == "" {
		log.Fatal("JWT_REFRESH_SECRET environment variable is required")
	}

	return cfg, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) int {
	if valueStr := os.Getenv(key); valueStr != "" {
		if value, err := strconv.Atoi(valueStr); err == nil {
			return value
		}
	}
	return defaultValue
}

// parseDuration parses duration strings including days (e.g., "10d", "24h", "30m")
func parseDuration(s string) (time.Duration, error) {
	// Handle days format
	if len(s) > 0 && s[len(s)-1] == 'd' {
		daysStr := s[:len(s)-1]
		days, err := strconv.Atoi(daysStr)
		if err != nil {
			return 0, fmt.Errorf("invalid days format: %s", daysStr)
		}
		return time.Duration(days) * 24 * time.Hour, nil
	}

	// Handle standard Go duration format
	return time.ParseDuration(s)
}
