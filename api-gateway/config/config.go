package config

import (
	"os"
)

type Config struct {
	GatewayHttpPort string

	UserServiceAddress      string
	AuthServiceAddress      string
	ContentServiceAddress   string
	ChatServiceAddress      string
	CommunityServiceAddress string

	ChatWebsocketAddress string

	FrontendUrl string
	ApiBaseUrl  string

	SupabaseUrl    string
	SupabaseKey    string
	SupabaseBucket string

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
		GatewayHttpPort: getEnv("GATEWAY_HTTP_PORT"),

		UserServiceAddress:      getEnv("USER_SERVICE_GRPC_ADDRESS"),
		AuthServiceAddress:      getEnv("AUTH_SERVICE_GRPC_ADDRESS"),
		ContentServiceAddress:   getEnv("CONTENT_SERVICE_GRPC_ADDRESS"),
		ChatServiceAddress:      getEnv("CHAT_SERVICE_GRPC_ADDRESS"),
		CommunityServiceAddress: getEnv("COMMUNITY_SERVICE_GRPC_ADDRESS"),

		ChatWebsocketAddress: getEnv("CHAT_WEBSOCKET_ADDRESS"),

		FrontendUrl: getEnv("FRONTEND_URL"),
		ApiBaseUrl:  "http://localhost:" + getEnv("GATEWAY_HTTP_PORT"),

		SupabaseUrl:    getEnv("SUPABASE_URL"),
		SupabaseKey:    getEnv("SUPABASE_KEY"),
		SupabaseBucket: getEnv("SUPABASE_BUCKET"),

		LogMode: getEnv("LOG_MODE"),
	}

	return config
}
