package config

import (
	"os"
)

type Config struct {
	SMTPHost string
	SMTPPort string
	Username string
	Password string
	From     string

	RabbitMQHost     string
	RabbitMQPort     string
	RabbitMQUsername string
	RabbitMQPassword string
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
		SMTPHost: getEnv("SMTP_HOST"),
		SMTPPort: getEnv("SMTP_PORT"),
		Username: getEnv("SMTP_USERNAME"),
		Password: getEnv("SMTP_PASSWORD"),
		From:     getEnv("SMTP_SENDER"),

		RabbitMQHost:     getEnv("RABBITMQ_HOST"),
		RabbitMQPort:     getEnv("RABBITMQ_PORT"),
		RabbitMQUsername: getEnv("RABBITMQ_USERNAME"),
		RabbitMQPassword: getEnv("RABBITMQ_PASSWORD"),
	}

	return config
}
