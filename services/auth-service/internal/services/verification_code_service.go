package services

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"math/rand"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/pkg/cache"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/pkg/mq"
	amqp "github.com/rabbitmq/amqp091-go"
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
		log.Printf("Error saving verification code to Redis for %s: %v", email, err)
		return -1, err
	}

	ch, err := mq.GetRabbitMQChannel()
	if err != nil {
		log.Printf("Error getting RabbitMQ channel: %v", err)
	} else {
		defer ch.Close()

		exchangeName := "verification_exchange"
		routingKey := "verification.email"
		queueName := "email_queue"

		err = ch.ExchangeDeclare(
			exchangeName,
			"direct",
			true,
			false,
			false,
			false,
			nil,
		)
		if err != nil {
			log.Printf("Error declaring exchange %s: %v", exchangeName, err)
		}

		_, err = ch.QueueDeclare(
			queueName,
			true,
			false,
			false,
			false,
			nil,
		)
		if err != nil {
			log.Printf("Error declaring queue %s: %v", queueName, err)
		}

		err = ch.QueueBind(
			queueName,
			routingKey,
			exchangeName,
			false,
			nil,
		)
		if err != nil {
			log.Printf("Error binding queue %s to exchange %s with key %s: %v", queueName, exchangeName, routingKey, err)
		}

		message := models.VerificationMessage{
			Email:            email,
			VerificationCode: code,
		}
		messageBody, err := json.Marshal(message)
		if err != nil {
			log.Printf("Error marshalling verification message for %s: %v", email, err)
		} else {
			err = ch.PublishWithContext(ctx,
				exchangeName,
				routingKey,
				false,
				false,
				amqp.Publishing{
					ContentType: "application/json",
					Body:        messageBody,
				})
			if err != nil {
				log.Printf("Error publishing verification message for %s: %v", email, err)
			} else {
				log.Printf("Successfully published verification message for %s", email)
			}
		}
	}

	return code, nil
}

func VerifyCodeInRedis(email string, code int) (bool, error) {
	redis := cache.GetRedisClient()
	if redis == nil {
		log.Printf("Redis client is nil for %s", email)
		return false, errors.New("redis client is unavailable")
	}

	key := "verification-code:" + email

	// Check if the key exists first
	exists, err := redis.Exists(ctx, key).Result()
	if err != nil {
		log.Printf("Error checking if verification code exists for %s: %v", email, err)
		return false, err
	}

	if exists == 0 {
		log.Printf("Verification code for %s not found or expired", email)
		return false, errors.New("verification code not found or expired")
	}

	// Get the stored code from Redis
	storedCode, err := redis.Get(ctx, key).Int()
	if err != nil {
		log.Printf("Error retrieving verification code from Redis for %s: %v", email, err)
		return false, err
	}

	// Check if the provided code matches the stored code
	if storedCode != code {
		log.Printf("Invalid verification code for %s", email)
		return false, nil
	}

	// Code is valid, delete it from Redis so it can't be reused
	err = redis.Del(ctx, key).Err()
	if err != nil {
		log.Printf("Error deleting used verification code for %s: %v", email, err)
		// Continue even if deletion fails
	}

	return true, nil
}
