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

	WebsocketPort string
	GRPCPort      string

	UserServerGRPCPort string
	UserServiceAddress string

	AIServiceAddress string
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

		WebsocketPort: getEnv("WEBSOCKET_PORT"),
		GRPCPort:      getEnv("GRPC_PORT"),

		UserServiceAddress: getEnv("USER_SERVICE_ADDRESS"),
		AIServiceAddress:   getEnv("AI_SERVICE_ADDRESS"),
	}

	return config
}
