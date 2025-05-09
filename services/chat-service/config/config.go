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

	RabbitMQHost     string
	RabbitMQPort     string
	RabbitMQUsername string
	RabbitMQPassword string

	WebsocketPort string
	GRPCPort      string

	UserServerGRPCPort string
	UserServiceAddress string

	AIServiceAddress string

	LogMode string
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

		RabbitMQHost:     getEnv("RABBITMQ_HOST"),
		RabbitMQPort:     getEnv("RABBITMQ_PORT"),
		RabbitMQUsername: getEnv("RABBITMQ_USERNAME"),
		RabbitMQPassword: getEnv("RABBITMQ_PASSWORD"),

		WebsocketPort: getEnv("WEBSOCKET_PORT"),
		GRPCPort:      getEnv("GRPC_PORT"),

		UserServiceAddress: getEnv("USER_SERVICE_ADDRESS"),
		AIServiceAddress:   getEnv("AI_SERVICE_ADDRESS"),

		LogMode: getEnv("LOG_MODE"),
	}

	return config
}
