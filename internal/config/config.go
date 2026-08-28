package config

import (
	"fmt"

	"github.com/ilyakaznacheev/cleanenv"
)

type ConfigDatabase struct {
	Port     string `yaml:"port" env:"DB_PORT" env-default:"5434"`
	Host     string `yaml:"host" env:"DB_HOST" env-default:"localhost"`
	Name     string `yaml:"name" env:"DB_NAME" env-default:"postgres"`
	User     string `yaml:"user" env:"DB_USER" env-default:"postgres"`
	Password string `yaml:"password" env:"DB_PASSWORD" env-default:"postgres_password"`
}

func MustLoad() *ConfigDatabase {
	var cfg ConfigDatabase
	err := cleanenv.ReadConfig(".env", &cfg)
	if err != nil {
		panic(fmt.Errorf("read config panic, err: %w", err))
	}
	return &cfg
}
