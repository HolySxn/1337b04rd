package config

import "os"

type (
	S3 struct {
		// Add fields for S3 configuration if needed
	}

	Postgres struct {
		User string
		Pass string
		Host string
		Port string
		Name string
	}

	Config struct {
		Postgres Postgres
		S3       S3
		LogLvl   string
		Port     string
		Secret   string
	}
)

func GetConfig() *Config {
	cfg := &Config{}

	cfg.Postgres.User = getEnv("DB_USER", "postgres")
	cfg.Postgres.Pass = getEnv("DB_PASS", "postgres")
	cfg.Postgres.Host = getEnv("DB_HOST", "localhost")
	cfg.Postgres.Port = getEnv("DB_PORT", "5432")
	cfg.Postgres.Name = getEnv("DB_NAME", "imgBoard")
	cfg.LogLvl = getEnv("LOG_LVL", "dev")
	cfg.Port = getEnv("PORT", "8080")
	cfg.Secret = getEnv("SECRET_KEY", "default_secret_key")
	// Add S3 configuration if needed

	return cfg
}

func getEnv(key, defaultValue string) string {
	if value, exists := os.LookupEnv(key); exists && value != "" {
		return value
	}
	return defaultValue
}
