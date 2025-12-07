package config

import (
	"os"
)

type Config struct {
	DatabaseURL      string
	DatabaseType     string // "firestore", "supabase", "neon", "mongodb"
	JWTSecret        string
	OTPSecret        string
	EncryptionKey    string
	GoogleClientID   string
	GoogleSecret     string
	Environment      string
	Port             string
}

func Load() (*Config, error) {
	return &Config{
		DatabaseURL:      getEnv("DATABASE_URL", ""),
		DatabaseType:     getEnv("DATABASE_TYPE", "firestore"),
		JWTSecret:        getEnv("JWT_SECRET", ""),
		OTPSecret:        getEnv("OTP_SECRET", ""),
		EncryptionKey:    getEnv("ENCRYPTION_KEY", ""),
		GoogleClientID:   getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleSecret:     getEnv("GOOGLE_SECRET", ""),
		Environment:      getEnv("ENVIRONMENT", "development"),
		Port:             getEnv("PORT", "8080"),
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

