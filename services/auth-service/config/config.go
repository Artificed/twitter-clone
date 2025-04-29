package config

import (
	"os"
)

type Config struct {
	UserServerGRPCPort string
	UserServiceAddress string
	GRPCPort           string
	JwtSecretKey       string
	RedisHost          string
	RedisPort          string
	RabbitMQHost       string
	RabbitMQPort       string
	RabbitMQUsername   string
	RabbitMQPassword   string
	RecaptchaSecretKey string
	GoogleClientId     string
	GoogleClientSecret string
	GoogleRedirectUrl  string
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
		UserServiceAddress: getEnv("USER_SERVICE_ADDRESS"),
		GRPCPort:           getEnv("GRPC_PORT"),
		JwtSecretKey:       getEnv("JWT_SECRET_KEY"),
		RedisHost:          getEnv("REDIS_HOST"),
		RedisPort:          getEnv("REDIS_PORT"),
		RabbitMQHost:       getEnv("RABBITMQ_HOST"),
		RabbitMQPort:       getEnv("RABBITMQ_PORT"),
		RabbitMQUsername:   getEnv("RABBITMQ_USERNAME"),
		RabbitMQPassword:   getEnv("RABBITMQ_PASSWORD"),
		RecaptchaSecretKey: getEnv("RECAPTCHA_SECRET_KEY"),
		GoogleClientId:     getEnv("GOOGLE_CLIENT_ID"),
		GoogleClientSecret: getEnv("GOOGLE_CLIENT_SECRET"),
		GoogleRedirectUrl:  getEnv("GOOGLE_REDIRECT_URL"),
	}

	return config
}
