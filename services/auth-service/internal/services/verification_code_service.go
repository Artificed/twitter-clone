package services

import (
	"context"
	"encoding/json"
	"log"
	"math/rand"
	"time"

	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/pkg/cache"
	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/pkg/mq"
	amqp "github.com/rabbitmq/amqp091-go"
)

var ctx = context.Background()

type VerificationMessage struct {
	Email string `json:"email"`
	Code  int    `json:"code"`
}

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
			exchangeName, // name
			"direct",     // type
			true,         // durable
			false,        // auto-deleted
			false,        // internal
			false,        // no-wait
			nil,          // arguments
		)
		if err != nil {
			log.Printf("Error declaring exchange %s: %v", exchangeName, err)
		}

		_, err = ch.QueueDeclare(
			queueName, // name
			true,      // durable
			false,     // delete when unused
			false,     // exclusive
			false,     // no-wait
			nil,       // arguments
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

		message := VerificationMessage{
			Email: email,
			Code:  code,
		}
		messageBody, err := json.Marshal(message)
		if err != nil {
			log.Printf("Error marshalling verification message for %s: %v", email, err)
		} else {
			// Publish message
			err = ch.PublishWithContext(ctx,
				exchangeName, // exchange
				routingKey,   // routing key
				false,        // mandatory
				false,        // immediate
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
