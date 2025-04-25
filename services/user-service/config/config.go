package config

import (
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	PostgresUsername string
	PostgresPassword string
	PostgresHost     string
	PostgresPort     string
	PostgresDB       string
}

var config *Config

func getEnv(key string) string {
	env := os.Getenv(key)

	if env == "" {
		panic(key + " is not set!")
	}

	return env
}

func GetInstance() *Config {
	if config != nil {
		return config
	}

	if err := godotenv.Load(); err != nil {
		panic("Failed to load .env file!")
	}

	config = &Config{
		PostgresUsername: getEnv("POSTGRES_USERNAME"),
		PostgresPassword: getEnv("POSTGRES_PASSWORD"),
		PostgresHost:     getEnv("POSTGRES_HOST"),
		PostgresPort:     getEnv("POSTGRES_PORT"),
		PostgresDB:       getEnv("POSTGRES_DB"),
	}

	return config
}
