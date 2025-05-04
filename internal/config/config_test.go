package config

import (
	"context"
	"os"
	"reflect"
	"testing"
)

func TestGetConfig(t *testing.T) {
	originalEnv := map[string]string{
		"DB_USER":    os.Getenv("DB_USER"),
		"DB_PASS":    os.Getenv("DB_PASS"),
		"DB_HOST":    os.Getenv("DB_HOST"),
		"DB_PORT":    os.Getenv("DB_PORT"),
		"DB_NAME":    os.Getenv("DB_NAME"),
		"LOG_LVL":    os.Getenv("LOG_LVL"),
		"PORT":       os.Getenv("PORT"),
		"SECRET_KEY": os.Getenv("SECRET_KEY"),
	}

	defer func() {
		for key, value := range originalEnv {
			if value == "" {
				os.Unsetenv(key)
			} else {
				os.Setenv(key, value)
			}
		}
	}()

	tests := []struct {
		name     string
		envVars  map[string]string
		expected Config
	}{
		{
			name:    "Default values",
			envVars: map[string]string{},
			expected: Config{
				Postgres: Postgres{
					User: "postgres",
					Pass: "postgres",
					Host: "localhost",
					Port: "5432",
					Name: "imgBoard",
				},
				LogLvl: "dev",
				Port:   "8080",
				Secret: "default_secret_key",
			},
		},
		{
			name: "Custom environment variables",
			envVars: map[string]string{
				"DB_USER":    "testuser",
				"DB_PASS":    "testpass",
				"DB_HOST":    "testhost",
				"DB_PORT":    "5433",
				"DB_NAME":    "testdb",
				"LOG_LVL":    "prod",
				"PORT":       "9090",
				"SECRET_KEY": "test_secret",
			},
			expected: Config{
				Postgres: Postgres{
					User: "testuser",
					Pass: "testpass",
					Host: "testhost",
					Port: "5433",
					Name: "testdb",
				},
				LogLvl: "prod",
				Port:   "9090",
				Secret: "test_secret",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for key := range originalEnv {
				os.Unsetenv(key)
			}
			for key, value := range tt.envVars {
				os.Setenv(key, value)
			}

			cfg := GetConfig()

			if !reflect.DeepEqual(*cfg, tt.expected) {
				t.Errorf("GetConfig() = %+v, want %+v", *cfg, tt.expected)
			}
		})
	}
}

func TestGetEnv(t *testing.T) {
	originalValue := os.Getenv("TEST_KEY")
	defer func() {
		if originalValue == "" {
			os.Unsetenv("TEST_KEY")
		} else {
			os.Setenv("TEST_KEY", originalValue)
		}
	}()

	tests := []struct {
		name         string
		key          string
		defaultValue string
		envValue     string
		setEnv       bool
		expected     string
	}{
		{
			name:         "Environment variable exists",
			key:          "TEST_KEY",
			defaultValue: "default",
			envValue:     "env_value",
			setEnv:       true,
			expected:     "env_value",
		},
		{
			name:         "Environment variable empty",
			key:          "TEST_KEY",
			defaultValue: "default",
			envValue:     "",
			setEnv:       true,
			expected:     "default",
		},
		{
			name:         "Environment variable not set",
			key:          "TEST_KEY",
			defaultValue: "default",
			setEnv:       false,
			expected:     "default",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.setEnv {
				os.Setenv(tt.key, tt.envValue)
			} else {
				os.Unsetenv(tt.key)
			}

			result := getEnv(tt.key, tt.defaultValue)
			if result != tt.expected {
				t.Errorf("getEnv(%q, %q) = %q, want %q", tt.key, tt.defaultValue, result, tt.expected)
			}
		})
	}
}

func TestNewDependencies(t *testing.T) {
	ctx := context.Background()

	t.Run("WithLogger option", func(t *testing.T) {
		deps, err := NewDependencies(ctx, WithLogger(EnvDev))
		if err != nil {
			t.Fatalf("NewDependencies failed: %v", err)
		}
		defer deps.Close()

		if deps.Logger == nil {
			t.Error("Expected Logger to be set")
		}
	})

	t.Run("WithPostgres option signature", func(t *testing.T) {
		opt := WithPosgres("user", "pass", "host", "port", "dbname")
		deps := &Dependencies{}
		err := opt(ctx, deps)
		if err == nil {
			t.Error("Expected error due to invalid PostgreSQL connection")
		}
		if deps.Postgres != nil {
			t.Error("Postgres pool should not be set on connection failure")
		}
	})
}

func TestDependencies_Close(t *testing.T) {
	deps := &Dependencies{
		Postgres: nil,
	}

	var nilDeps *Dependencies
	nilDeps.Close()

	deps.Close()
}
