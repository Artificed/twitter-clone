package services

import (
	"context"
	"math/rand"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/pkg/cache"
)

var ctx = context.Background()

func generateVerificationCode() int {
	rand.Seed(time.Now().UnixNano())
	return rand.Intn(900000) + 100000
}

func sendVerificationCode(email string) (int, error) {
	redis := cache.GetRedisClient()
	code := generateVerificationCode()
	key := "verification-code:" + email

	err := redis.Set(ctx, key, code, 5*time.Minute).Err()
	if err != nil {
		return -1, err
	}

	return code, nil
}
