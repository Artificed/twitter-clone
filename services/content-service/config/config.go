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

	UserServiceAddress      string
	ChatServiceAddress      string
	CommunityServiceAddress string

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

		UserServiceAddress:      getEnv("USER_SERVICE_ADDRESS"),
		ChatServiceAddress:      getEnv("CHAT_SERVICE_ADDRESS"),
		CommunityServiceAddress: getEnv("COMMUNITY_SERVICE_ADDRESS"),

		LogMode: getEnv("LOG_MODE"),
	}

	return config
}
