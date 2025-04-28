package config

import (
	"os"
)

type Config struct {
	PostgresUsername string
	PostgresPassword string
	PostgresHost     string
	PostgresPort     string
	PostgresDB       string

	GRPCPort string

	RedisHost string
	RedisPort string

	AuthServiceAddress string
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

	config = &Config{
		PostgresUsername: getEnv("DATABASE_USER"),
		PostgresPassword: getEnv("DATABASE_PASSWORD"),
		PostgresHost:     getEnv("DATABASE_HOST"),
		PostgresPort:     getEnv("DATABASE_PORT"),
		PostgresDB:       getEnv("DATABASE_NAME"),

		GRPCPort: getEnv("GRPC_PORT"),

		RedisHost: getEnv("REDIS_HOST"),
		RedisPort: getEnv("REDIS_PORT"),

		AuthServiceAddress: getEnv("AUTH_SERVICE_ADDRESS"),
	}

	return config
}
