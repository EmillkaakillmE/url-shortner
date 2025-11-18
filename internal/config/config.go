package config

import (
	"log"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Env         string `yaml:"env" env:"ENV" env-default:"dev" env-required:"true"`
	StoragePath string `yaml:"storage_path" env:"STORAGE_PATH" env-default:"./storage/storage.db" env-required:"true"`
	HttpServer  `yaml:"http_server"`
}

type HttpServer struct {
	Address     string        `yaml:"address" env:"ADDRESS" env-default:"localhost:8000" env-required:"true"`
	Timeout     time.Duration `yaml:"timeout" env:"TIMEOUT" env-default:"4s" env-required:"false"`
	IdleTimeout time.Duration `yaml:"idle_timeout" env:"IDLE_TIMEOUT" env-default:"60s" env-required:"false"`
}

// MustLoad Приставка Must используется, когда функция при неудачном исполнении вместо возврата ошибки будет паниковать
func MustLoad(configPath string) *Config {
	//check if file exists
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		log.Fatalf("Config file does not exist: %s", configPath)
	}

	var cfg Config

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		log.Fatalf("Failed to read config: %v", err)
	}

	return &cfg
}
