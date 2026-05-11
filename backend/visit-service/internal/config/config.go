// Package config loads and validates environment variables for the Visit Service.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all runtime configuration for the Visit Service.
type Config struct {
	Server   ServerConfig
	DB       DBConfig
	JWT      JWTConfig
	Services ServicesConfig
	QR       QRConfig
	App      AppConfig
}

// ServerConfig holds HTTP server settings.
type ServerConfig struct {
	Port string
	Env  string
}

// DBConfig holds PostgreSQL connection settings.
type DBConfig struct {
	Host        string
	Port        string
	Name        string
	User        string
	Password    string
	SSLMode     string
	MaxOpenConn int
	MaxIdleConn int
	ConnTimeout time.Duration
	DSN         string
}

// JWTConfig holds JWT validation settings.
type JWTConfig struct {
	Secret        string
	AccessExpiry  time.Duration
}

// ServicesConfig holds downstream service base URLs.
type ServicesConfig struct {
	AuthServiceURL     string
	PointServiceURL    string
	BusinessServiceURL string
}

// QRConfig holds QR code generation settings.
type QRConfig struct {
	BaseURL string
}

// AppConfig holds application metadata.
type AppConfig struct {
	Name    string
	Version string
}

// Load reads .env (if present) then environment variables into a Config.
// Returns an error if any required variable is missing.
func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{}

	cfg.Server.Port = getEnv("SERVER_PORT", "8004")
	cfg.Server.Env = getEnv("SERVER_ENV", "development")

	cfg.DB.Host = getEnv("DB_HOST", "localhost")
	cfg.DB.Port = getEnv("DB_PORT", "5432")
	cfg.DB.Name = getEnv("DB_NAME", "maimelali_dev")
	cfg.DB.User = getEnv("DB_USER", "postgres")
	cfg.DB.Password = mustEnv("DB_PASSWORD")
	cfg.DB.SSLMode = getEnv("DB_SSL_MODE", "disable")

	maxOpen, _ := strconv.Atoi(getEnv("DB_MAX_OPEN_CONNS", "25"))
	maxIdle, _ := strconv.Atoi(getEnv("DB_MAX_IDLE_CONNS", "5"))
	cfg.DB.MaxOpenConn = maxOpen
	cfg.DB.MaxIdleConn = maxIdle

	timeout, _ := time.ParseDuration(getEnv("DB_CONN_TIMEOUT", "5s"))
	cfg.DB.ConnTimeout = timeout

	cfg.DB.DSN = fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.DB.User, cfg.DB.Password, cfg.DB.Host, cfg.DB.Port, cfg.DB.Name, cfg.DB.SSLMode,
	)

	secret := mustEnv("JWT_SECRET")
	cfg.JWT.Secret = secret

	expiry, _ := time.ParseDuration(getEnv("JWT_ACCESS_EXPIRY", "15m"))
	cfg.JWT.AccessExpiry = expiry

	cfg.Services.AuthServiceURL = getEnv("AUTH_SERVICE_URL", "http://localhost:8001")
	cfg.Services.PointServiceURL = getEnv("POINT_SERVICE_URL", "http://localhost:8002")
	cfg.Services.BusinessServiceURL = getEnv("BUSINESS_SERVICE_URL", "http://localhost:8003")

	cfg.QR.BaseURL = getEnv("QR_BASE_URL", "https://maimelali.com/scan")

	cfg.App.Name = getEnv("APP_NAME", "MaiMelali Visit Service")
	cfg.App.Version = getEnv("APP_VERSION", "1.0.0")

	return cfg, nil
}

// getEnv returns the env value or a default fallback.
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// mustEnv returns the env value or panics with a descriptive message.
func mustEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required environment variable %q is not set", key))
	}
	return v
}
