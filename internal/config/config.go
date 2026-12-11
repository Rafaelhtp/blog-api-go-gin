package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

const (
	defaultAppKey        = "default_secret_key"
	defaultAdminPassword = "admin"
)

// ErrInsecureProductionConfig dikembalikan saat APP_ENV=production tetapi
// secret masih kosong atau memakai nilai default.
var ErrInsecureProductionConfig = errors.New("konfigurasi production tidak aman")

type Config struct {
	AppEnv               string
	AppPort              string
	AppKey               string
	AdminUsername        string
	AdminPassword        string
	DBConnection         string
	DBHost               string
	DBPort               string
	DBDatabase           string
	DBUsername           string
	DBPassword           string
	DBSSLMode            string
	SearchEngineEndpoint string
	OpenAIEndpoint       string
	OpenAIKey            string
	OpenAIModel          string
}

// LoadConfig membaca konfigurasi dari environment (dan file .env bila ada),
// lalu memvalidasinya. Di production, APP_KEY dan ADMIN_PASSWORD wajib diisi
// dengan nilai selain default.
func LoadConfig(envFiles ...string) (*Config, error) {
	_ = godotenv.Load(envFiles...)

	cfg := &Config{
		AppEnv:               getEnv("APP_ENV", "development"),
		AppPort:              getEnv("APP_PORT", "8081"),
		AppKey:               getEnv("APP_KEY", defaultAppKey),
		AdminUsername:        getEnv("ADMIN_USERNAME", "admin"),
		AdminPassword:        getEnv("ADMIN_PASSWORD", defaultAdminPassword),
		DBConnection:         getEnv("DB_CONNECTION", "pgsql"),
		DBHost:               getEnv("DB_HOST", "127.0.0.1"),
		DBPort:               getEnv("DB_PORT", "5432"),
		DBDatabase:           getEnv("DB_DATABASE", "pabwe_p9_blog"),
		DBUsername:           getEnv("DB_USERNAME", "postgres"),
		DBPassword:           getEnv("DB_PASSWORD", ""),
		DBSSLMode:            getEnv("DB_SSLMODE", "disable"),
		SearchEngineEndpoint: getEnv("SEARCH_ENGINE_ENDPOINT", "https://delcom.org/api/v1/search"),
		OpenAIEndpoint:       getEnv("OPENAI_ENDPOINT", "https://delcom.org/api/v1"),
		OpenAIKey:            getEnv("OPENAI_KEY", ""),
		OpenAIModel:          getEnv("OPENAI_MODEL", "gpt-3.5-turbo"),
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// IsProduction bernilai true jika APP_ENV adalah "production" (case-insensitive, di-trim).
func (c *Config) IsProduction() bool {
	return strings.EqualFold(strings.TrimSpace(c.AppEnv), "production")
}

// Validate menolak secret kosong/default saat berjalan di production.
// Di environment lain, nilai default tetap diizinkan.
func (c *Config) Validate() error {
	if !c.IsProduction() {
		return nil
	}

	var problems []string
	if key := strings.TrimSpace(c.AppKey); key == "" || key == defaultAppKey {
		problems = append(problems, "APP_KEY wajib diisi dan tidak boleh bernilai default")
	}
	if pass := strings.TrimSpace(c.AdminPassword); pass == "" || pass == defaultAdminPassword {
		problems = append(problems, "ADMIN_PASSWORD wajib diisi dan tidak boleh bernilai default")
	}
	if len(problems) > 0 {
		return fmt.Errorf("%w: %s", ErrInsecureProductionConfig, strings.Join(problems, "; "))
	}
	return nil
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return fallback
}
