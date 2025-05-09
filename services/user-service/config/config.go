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

	AuthServiceAddress    string
	ContentServiceAddress string
	ChatServiceAddress    string

	RabbitMQHost     string
	RabbitMQPort     string
	RabbitMQUsername string
	RabbitMQPassword string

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

		GRPCPort: getEnv("GRPC_PORT"),

		RedisHost: getEnv("REDIS_HOST"),
		RedisPort: getEnv("REDIS_PORT"),

		AuthServiceAddress:    getEnv("AUTH_SERVICE_ADDRESS"),
		ContentServiceAddress: getEnv("CONTENT_SERVICE_ADDRESS"),
		ChatServiceAddress:    getEnv("CHAT_SERVICE_ADDRESS"),

		RabbitMQHost:     getEnv("RABBITMQ_HOST"),
		RabbitMQPort:     getEnv("RABBITMQ_PORT"),
		RabbitMQUsername: getEnv("RABBITMQ_USERNAME"),
		RabbitMQPassword: getEnv("RABBITMQ_PASSWORD"),

		LogMode: getEnv("LOG_MODE"),
	}

	return config
}
