package config

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	Addr               string
	GinMode            string
	DBHost             string
	DBPort             string
	DBName             string
	DBUser             string
	DBPassword         string
	DBTLS              bool
	ServiceVersion     string
	ServiceEnvironment string
	LogSuccessPath     string
	LogErrorPath       string
	UserRoleAdminToken string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, fmt.Errorf("load .env: %w", err)
	}

	logRoot := "/var/www/LOGGING/dmove-bed-dlas/Log"
	if runtime.GOOS == "windows" {
		logRoot = "D:/LOGGING/dmove-bed-dlas/Log"
	}
	dbTLS, err := strconv.ParseBool(envOr("DB_TLS", "false"))
	if err != nil {
		return Config{}, errors.New("DB_TLS must be a boolean")
	}
	cfg := Config{
		Addr:               envOr("APP_ADDR", "127.0.0.1:8080"),
		GinMode:            envOr("GIN_MODE", "release"),
		DBHost:             envOr("DB_HOST", "127.0.0.1"),
		DBPort:             envOr("DB_PORT", "3306"),
		DBName:             os.Getenv("DB_NAME"),
		DBUser:             os.Getenv("DB_USER"),
		DBPassword:         os.Getenv("DB_PASSWORD"),
		DBTLS:              dbTLS,
		ServiceVersion:     envOr("SERVICE_VERSION", "1.0.0"),
		ServiceEnvironment: envOr("SERVICE_ENVIRONMENT", "production"),
		LogSuccessPath:     envOr("LOG_SUCCESS_PATH", logRoot+"/{Year-Month}/{Day}/Log_success.log"),
		LogErrorPath:       envOr("LOG_ERROR_PATH", logRoot+"/{Year-Month}/{Day}/Log_error.log"),
		UserRoleAdminToken: os.Getenv("USER_ROLE_ADMIN_TOKEN"),
	}
	if cfg.DBName == "" || cfg.DBUser == "" {
		return Config{}, errors.New("DB_NAME and DB_USER are required")
	}
	if cfg.GinMode != "debug" && cfg.GinMode != "release" && cfg.GinMode != "test" {
		return Config{}, errors.New("GIN_MODE must be debug, release, or test")
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
