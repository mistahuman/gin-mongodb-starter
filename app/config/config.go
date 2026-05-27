package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURI   string
	MongoDB    string
	AppName    string
	AppVersion string
	Port       string
}

func Load() *Config {
	_ = godotenv.Load()
	return &Config{
		MongoURI:   getEnv("MONGO_URI", "mongodb://localhost:27017"),
		MongoDB:    getEnv("MONGO_DB", "mydatabase"),
		AppName:    getEnv("APP_NAME", "gin-mongodb-starter"),
		AppVersion: getEnv("APP_VERSION", "0.0.1"),
		Port:       getEnv("PORT", "8000"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
