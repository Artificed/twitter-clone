package config

import (
	"os"
)

type Config struct {
	GatewayHttpPort string

	UserServiceAddress    string
	AuthServiceAddress    string
	ContentServiceAddress string
	ChatServiceAddress    string

	ChatWebsocketAddress string

	FrontendUrl string
	ApiBaseUrl  string

	SupabaseUrl    string
	SupabaseKey    string
	SupabaseBucket string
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
		FrontendUrl:           getEnv("FRONTEND_URL"),
		UserServiceAddress:    getEnv("USER_SERVICE_GRPC_ADDRESS"),
		AuthServiceAddress:    getEnv("AUTH_SERVICE_GRPC_ADDRESS"),
		ContentServiceAddress: getEnv("CONTENT_SERVICE_GRPC_ADDRESS"),
		ChatServiceAddress:    getEnv("CHAT_SERVICE_GRPC_ADDRESS"),
		ChatWebsocketAddress:  getEnv("CHAT_WEBSOCKET_ADDRESS"),
		GatewayHttpPort:       getEnv("GATEWAY_HTTP_PORT"),
		ApiBaseUrl:            "http://localhost:" + getEnv("GATEWAY_HTTP_PORT"),
		SupabaseUrl:           getEnv("SUPABASE_URL"),
		SupabaseKey:           getEnv("SUPABASE_KEY"),
		SupabaseBucket:        getEnv("SUPABASE_BUCKET"),
	}

	return config
}
