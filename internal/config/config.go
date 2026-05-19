package config

import "os"

type Config struct {
	AppAddr    string
	DBDsn      string
	JWTSecret  string
	CORSOrigin string
}

func LoadConfig() Config {
	return Config{
		AppAddr:    getEnv("APP_ADDR", ":8080"),
		DBDsn:      getEnv("DB_DSN", "postgres://postgres:postgres@localhost:5432/parking?sslmode=disable"),
		JWTSecret:  getEnv("JWT_SECRET", "dev-secret-change-me"),
		CORSOrigin: getEnv("CORS_ORIGIN", "http://localhost:8080"),
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
