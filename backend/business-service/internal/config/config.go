// Package config loads and validates all runtime configuration for the MaiMelali Business Service.
// Every value originates from environment variables; no hardcoded defaults for sensitive fields.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config aggregates all service configuration sections.
type Config struct {
	Server    ServerConfig
	Database  DatabaseConfig
	JWT       JWTConfig
	Auth      AuthConfig
	Point     PointConfig
	RateLimit RateLimitConfig
	App       AppConfig
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Port string
	Env  string
}

// DatabaseConfig holds PostgreSQL connection parameters.
type DatabaseConfig struct {
	Host         string
	Port         string
	Name         string
	User         string
	Password     string
	SSLMode      string
	MaxOpenConns int
	MaxIdleConns int
	ConnTimeout  time.Duration
}

// DSN builds the PostgreSQL connection string from individual config fields.
func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s dbname=%s user=%s password=%s sslmode=%s connect_timeout=%d",
		d.Host, d.Port, d.Name, d.User, d.Password, d.SSLMode,
		int(d.ConnTimeout.Seconds()),
	)
}

// JWTConfig holds the shared signing secret (identical to the Auth Service's secret).
type JWTConfig struct {
	Secret       string
	AccessExpiry time.Duration
}

// AuthConfig holds the base URL for the Auth Service (inter-service calls).
type AuthConfig struct {
	ServiceURL string
}

// PointConfig holds the base URL for the Point Service (inter-service calls).
type PointConfig struct {
	ServiceURL string
}

// RateLimitConfig defines the sliding-window rate limit per IP.
type RateLimitConfig struct {
	Requests int
	Window   time.Duration
}

// AppConfig holds service identity metadata.
type AppConfig struct {
	Name    string
	Version string
}

// Load reads configuration from the environment (with optional .env file fallback).
// Returns an error listing every missing required variable.
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{}
	var errs []string

	// --- Server ---
	cfg.Server.Port = getEnvOrDefault("SERVER_PORT", "8003")
	cfg.Server.Env = getEnvOrDefault("SERVER_ENV", "development")

	// --- Database ---
	cfg.Database.Host = requireEnv("DB_HOST", &errs)
	cfg.Database.Port = getEnvOrDefault("DB_PORT", "5432")
	cfg.Database.Name = requireEnv("DB_NAME", &errs)
	cfg.Database.User = requireEnv("DB_USER", &errs)
	cfg.Database.Password = requireEnv("DB_PASSWORD", &errs)
	cfg.Database.SSLMode = getEnvOrDefault("DB_SSL_MODE", "disable")
	cfg.Database.MaxOpenConns = getEnvInt("DB_MAX_OPEN_CONNS", 25)
	cfg.Database.MaxIdleConns = getEnvInt("DB_MAX_IDLE_CONNS", 5)
	cfg.Database.ConnTimeout = getEnvDuration("DB_CONN_TIMEOUT", 5*time.Second)

	// --- JWT (must match Auth Service JWT_SECRET exactly) ---
	jwtSecret := requireEnv("JWT_SECRET", &errs)
	if len(jwtSecret) >= 1 && len(jwtSecret) < 32 {
		errs = append(errs, "JWT_SECRET must be at least 32 characters")
	}
	cfg.JWT.Secret = jwtSecret
	cfg.JWT.AccessExpiry = getEnvDuration("JWT_ACCESS_EXPIRY", 15*time.Minute)

	// --- Downstream services ---
	cfg.Auth.ServiceURL = getEnvOrDefault("AUTH_SERVICE_URL", "http://localhost:8001")
	cfg.Point.ServiceURL = getEnvOrDefault("POINT_SERVICE_URL", "http://localhost:8002")

	// --- Rate Limiting ---
	cfg.RateLimit.Requests = getEnvInt("RATE_LIMIT_REQUESTS", 60)
	cfg.RateLimit.Window = getEnvDuration("RATE_LIMIT_WINDOW", time.Minute)

	// --- App ---
	cfg.App.Name = getEnvOrDefault("APP_NAME", "MaiMelali Business Service")
	cfg.App.Version = getEnvOrDefault("APP_VERSION", "1.0.0")

	if len(errs) > 0 {
		return nil, fmt.Errorf("config: missing required environment variables: %v", errs)
	}
	return cfg, nil
}

func requireEnv(key string, errs *[]string) string {
	v := os.Getenv(key)
	if v == "" {
		*errs = append(*errs, key)
	}
	return v
}

func getEnvOrDefault(key, defaultVal string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return defaultVal
	}
	return n
}

func getEnvDuration(key string, defaultVal time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return defaultVal
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return defaultVal
	}
	return d
}
