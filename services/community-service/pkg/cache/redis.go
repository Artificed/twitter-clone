package cache

import (
	"context"

	"github.com/Acad600-TPA/WEB-PL-242/services/community-service/config"
	"github.com/redis/go-redis/v9"
)

var (
	ctx    = context.Background()
	client *redis.Client
)

func GetRedisClient() *redis.Client {
	if client != nil {
		return client
	}

	conf := config.GetInstance()

	client = redis.NewClient(&redis.Options{
		Addr:     conf.RedisHost + ":" + conf.RedisPort,
		Password: "",
		DB:       0,
	})

	return client
}
