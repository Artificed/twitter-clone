package config

import (
	"os"
)

type Config struct {
	GatewayHttpPort    string
	UserServiceAddress string
	FrontendUrl        string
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
		FrontendUrl:        getEnv("FRONTEND_URL"),
		UserServiceAddress: getEnv("USER_SERVICE_GRPC_ADDRESS"),
		GatewayHttpPort:    getEnv("GATEWAY_HTTP_PORT"),
	}

	return config
}
