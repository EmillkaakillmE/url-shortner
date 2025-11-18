package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	Node        string
	ApiAddress  string
	DatabaseUrl string
	CacheUrl    string
	Timeout     time.Duration
	IdleTimeout time.Duration
}

// MustLoad Приставка Must используется, когда функция при неудачном исполнении вместо возврата ошибки будет паниковать
func MustLoad() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	return &Config{
		Node:        getEnv("NODE", "local"),
		ApiAddress:  getEnv("API_ADDRESS", "localhost:8080"),
		DatabaseUrl: os.Getenv("DATABASE_URL"),
		CacheUrl:    os.Getenv("CACHE_URL"),
		Timeout:     getEnvAsDuration("TIMEOUT", time.Second*4),
		IdleTimeout: getEnvAsDuration("IDLE_TIMEOUT", time.Second*60),
	}
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func getEnvAsDuration(key string, defaultValue time.Duration) time.Duration {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}

	//(например, "10s", "5m")
	if duration, err := time.ParseDuration(valueStr); err == nil {
		return duration
	}

	if value, err := strconv.Atoi(valueStr); err == nil {
		return time.Duration(value) * time.Second
	}

	log.Printf("Invalid duration format for %s: %s, using default: %v", key, valueStr, defaultValue)
	return defaultValue
}
