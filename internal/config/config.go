package config

import (
	"os"
	"time"

	"github.com/spf13/viper"
)

// Config holds runtime configuration values.
type Config struct {
	Env         string
	HTTPAddr    string
	DatabaseURL string
	JWTSecret   string        `env:"JWT_SECRET,required"`
	JWTExpiry   time.Duration `env:"JWT_EXPIRY,default:24h"`

	GoogleClientID string `env:"GOOGLE_CLIENT_ID,required"`
}

// Load builds a Config from environment variables.
func Load() (*Config, error) {
	v := viper.New()
	v.AutomaticEnv()

	// defaults
	v.SetDefault("APP_ENV", "development")
	v.SetDefault("HTTP_ADDR", ":8080")
	v.SetDefault("JWT_EXPIRY", "24h")

	cfg := &Config{
		Env:            v.GetString("APP_ENV"),
		HTTPAddr:       v.GetString("HTTP_ADDR"),
		DatabaseURL:    v.GetString("DATABASE_URL"),
		JWTSecret:      v.GetString("JWT_SECRET"),
		JWTExpiry:      v.GetDuration("JWT_EXPIRY"),
		GoogleClientID: v.GetString("GOOGLE_CLIENT_ID"),
	}

	return cfg, nil
}

// getEnv reads an environment variable or returns a default.
func getEnv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
