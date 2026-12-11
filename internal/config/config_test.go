package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func assertEqual(t *testing.T, expected, actual string) {
	t.Helper()
	if expected != actual {
		t.Fatalf("expected %q, got %q", expected, actual)
	}
}

func TestLoadConfig_Defaults(t *testing.T) {
	keys := []string{
		"APP_ENV", "APP_PORT", "APP_KEY",
		"ADMIN_USERNAME", "ADMIN_PASSWORD",
		"DB_CONNECTION", "DB_HOST", "DB_PORT", "DB_DATABASE", "DB_USERNAME", "DB_PASSWORD", "DB_SSLMODE",
		"SEARCH_ENGINE_ENDPOINT", "OPENAI_ENDPOINT", "OPENAI_KEY", "OPENAI_MODEL",
	}
	for _, k := range keys {
		t.Setenv(k, "")
		_ = os.Unsetenv(k)
	}

	cfg, err := LoadConfig("non_existent.env")
	if err != nil {
		t.Fatalf("development defaults must load: %v", err)
	}

	assertEqual(t, "development", cfg.AppEnv)
	assertEqual(t, "8081", cfg.AppPort)
	assertEqual(t, "default_secret_key", cfg.AppKey)
	assertEqual(t, "admin", cfg.AdminUsername)
	assertEqual(t, "admin", cfg.AdminPassword)
	assertEqual(t, "pgsql", cfg.DBConnection)
	assertEqual(t, "127.0.0.1", cfg.DBHost)
	assertEqual(t, "5432", cfg.DBPort)
	assertEqual(t, "pabwe_p9_blog", cfg.DBDatabase)
	assertEqual(t, "postgres", cfg.DBUsername)
	assertEqual(t, "", cfg.DBPassword)
	assertEqual(t, "disable", cfg.DBSSLMode)
	assertEqual(t, "https://delcom.org/api/v1/search", cfg.SearchEngineEndpoint)
	assertEqual(t, "https://delcom.org/api/v1", cfg.OpenAIEndpoint)
	assertEqual(t, "", cfg.OpenAIKey)
	assertEqual(t, "gpt-3.5-turbo", cfg.OpenAIModel)
}

func TestLoadConfig_CustomEnvAndDotEnvFile(t *testing.T) {
	tmpDir := t.TempDir()
	envPath := filepath.Join(tmpDir, ".env")
	envContent := "APP_ENV=production\nAPP_PORT=9090\nAPP_KEY=my_secret\nADMIN_USERNAME=superadmin\nADMIN_PASSWORD=superpass\nDB_CONNECTION=sqlite\nDB_HOST=localhost\nDB_PORT=5433\nDB_DATABASE=test_db\nDB_USERNAME=dbuser\nDB_PASSWORD=dbpass\nDB_SSLMODE=require\nSEARCH_ENGINE_ENDPOINT=http://localhost:8000/search\nOPENAI_ENDPOINT=http://localhost:8000/v1\nOPENAI_KEY=sk-test\nOPENAI_MODEL=gpt-4o\n"
	if err := os.WriteFile(envPath, []byte(envContent), 0600); err != nil {
		t.Fatalf("failed writing temp env file: %v", err)
	}

	keys := []string{
		"APP_ENV", "APP_PORT", "APP_KEY",
		"ADMIN_USERNAME", "ADMIN_PASSWORD",
		"DB_CONNECTION", "DB_HOST", "DB_PORT", "DB_DATABASE", "DB_USERNAME", "DB_PASSWORD", "DB_SSLMODE",
		"SEARCH_ENGINE_ENDPOINT", "OPENAI_ENDPOINT", "OPENAI_KEY", "OPENAI_MODEL",
	}
	for _, k := range keys {
		t.Setenv(k, "")
		_ = os.Unsetenv(k)
	}

	cfg, err := LoadConfig(envPath)
	if err != nil {
		t.Fatalf("valid production config must load: %v", err)
	}

	assertEqual(t, "production", cfg.AppEnv)
	assertEqual(t, "9090", cfg.AppPort)
	assertEqual(t, "my_secret", cfg.AppKey)
	assertEqual(t, "superadmin", cfg.AdminUsername)
	assertEqual(t, "superpass", cfg.AdminPassword)
	assertEqual(t, "sqlite", cfg.DBConnection)
	assertEqual(t, "localhost", cfg.DBHost)
	assertEqual(t, "5433", cfg.DBPort)
	assertEqual(t, "test_db", cfg.DBDatabase)
	assertEqual(t, "dbuser", cfg.DBUsername)
	assertEqual(t, "dbpass", cfg.DBPassword)
	assertEqual(t, "require", cfg.DBSSLMode)
	assertEqual(t, "http://localhost:8000/search", cfg.SearchEngineEndpoint)
	assertEqual(t, "http://localhost:8000/v1", cfg.OpenAIEndpoint)
	assertEqual(t, "sk-test", cfg.OpenAIKey)
	assertEqual(t, "gpt-4o", cfg.OpenAIModel)
}

// clearConfigEnv mengosongkan seluruh variabel konfigurasi selama test berjalan.
func clearConfigEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{
		"APP_ENV", "APP_PORT", "APP_KEY",
		"ADMIN_USERNAME", "ADMIN_PASSWORD",
		"DB_CONNECTION", "DB_HOST", "DB_PORT", "DB_DATABASE", "DB_USERNAME", "DB_PASSWORD", "DB_SSLMODE",
		"SEARCH_ENGINE_ENDPOINT", "OPENAI_ENDPOINT", "OPENAI_KEY", "OPENAI_MODEL",
	} {
		t.Setenv(k, "")
		_ = os.Unsetenv(k)
	}
}

func TestLoadConfig_ProductionRejectsInsecureSecrets(t *testing.T) {
	const validKey, validPass = "a-long-random-production-secret", "S3cure-Admin-Pass"

	cases := []struct {
		name      string
		appEnv    string
		appKey    string
		adminPass string
		wantInErr []string
	}{
		{"APP_KEY kosong", "production", "", validPass, []string{"APP_KEY"}},
		{"APP_KEY hanya spasi", "production", "   ", validPass, []string{"APP_KEY"}},
		{"APP_KEY default", "production", "default_secret_key", validPass, []string{"APP_KEY"}},
		{"ADMIN_PASSWORD kosong", "production", validKey, "", []string{"ADMIN_PASSWORD"}},
		{"ADMIN_PASSWORD default", "production", validKey, "admin", []string{"ADMIN_PASSWORD"}},
		{"keduanya default, APP_ENV beda kapital & spasi", "  Production ", "", "", []string{"APP_KEY", "ADMIN_PASSWORD"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			clearConfigEnv(t)
			t.Setenv("APP_ENV", tc.appEnv)
			t.Setenv("APP_KEY", tc.appKey)
			t.Setenv("ADMIN_PASSWORD", tc.adminPass)

			cfg, err := LoadConfig("non_existent.env")
			if err == nil {
				t.Fatalf("expected error, got config %+v", cfg)
			}
			if !errors.Is(err, ErrInsecureProductionConfig) {
				t.Fatalf("expected ErrInsecureProductionConfig, got %v", err)
			}
			if cfg != nil {
				t.Fatal("config must be nil when validation fails")
			}
			for _, want := range tc.wantInErr {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("error %q must mention %s", err.Error(), want)
				}
			}
		})
	}
}

func TestLoadConfig_ProductionAcceptsExplicitSecrets(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("APP_ENV", "PRODUCTION")
	t.Setenv("APP_KEY", "a-long-random-production-secret")
	t.Setenv("ADMIN_PASSWORD", "S3cure-Admin-Pass")

	cfg, err := LoadConfig("non_existent.env")
	if err != nil {
		t.Fatalf("expected valid production config, got %v", err)
	}
	if !cfg.IsProduction() {
		t.Fatal("expected IsProduction to be true")
	}
	assertEqual(t, "a-long-random-production-secret", cfg.AppKey)
	assertEqual(t, "S3cure-Admin-Pass", cfg.AdminPassword)
}

func TestLoadConfig_NonProductionAllowsDefaults(t *testing.T) {
	for _, env := range []string{"development", "test", "staging"} {
		t.Run(env, func(t *testing.T) {
			clearConfigEnv(t)
			t.Setenv("APP_ENV", env)

			cfg, err := LoadConfig("non_existent.env")
			if err != nil {
				t.Fatalf("defaults must be allowed outside production: %v", err)
			}
			if cfg.IsProduction() {
				t.Fatal("expected IsProduction to be false")
			}
			assertEqual(t, "default_secret_key", cfg.AppKey)
			assertEqual(t, "admin", cfg.AdminPassword)
		})
	}
}
