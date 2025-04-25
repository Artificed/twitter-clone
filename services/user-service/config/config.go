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

	if err := godotenv.Load("../../.env"); err != nil {
		panic("Failed to load .env file!")
	}

	config = &Config{
		PostgresUsername: getEnv("USER_SERVICE_POSTGRES_DB_USER"),
		PostgresPassword: getEnv("USER_SERVICE_POSTGRES_DB_PASSWORD"),
		PostgresHost:     getEnv("USER_SERVICE_POSTGRES_HOST"),
		PostgresPort:     getEnv("USER_SERVICE_POSTGRES_PORT"),
		PostgresDB:       getEnv("USER_SERVICE_POSTGRES_DB"),
	}

	return config
}
