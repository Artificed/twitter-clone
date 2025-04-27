package config

import (
	"os"
)

type Config struct {
	GRPCPort string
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
		GRPCPort: getEnv("GRPC_PORT"),
	}

	return config
}
