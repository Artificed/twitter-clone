package config

import (
	"os"
)

type Config struct {
	UserServerGRPCPort string
	GRPCPort           string
	JwtSecretKey       string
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
		UserServerGRPCPort: getEnv("USER_SERVER_GRPC_PORT"),
		GRPCPort:           getEnv("GRPC_PORT"),
		JwtSecretKey:       getEnv("JWT_SECRET_KEY"),
	}

	return config
}
