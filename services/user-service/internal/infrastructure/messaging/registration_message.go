package messaging

import (
	"context"
	"encoding/json"
	"log"

	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/internal/domain/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/user-service/pkg/mq"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	registrationExchangeName = "registration_exchange"
	registrationRoutingKey   = "registration.success"
	registrationQueueName    = "registration_success_queue"
)

var ctx = context.Background()

func SendRegistrationSuccessMessage(email, username, userID string) error {
	ch, err := mq.GetRabbitMQChannel()
	if err != nil {
		log.Printf("Error getting RabbitMQ channel: %v", err)
		return err
	}
	defer ch.Close()

	err = ch.ExchangeDeclare(
		registrationExchangeName,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Printf("Error declaring exchange %s: %v", registrationExchangeName, err)
		return err
	}

	_, err = ch.QueueDeclare(
		registrationQueueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Printf("Error declaring queue %s: %v", registrationQueueName, err)
		return err
	}

	err = ch.QueueBind(
		registrationQueueName,
		registrationRoutingKey,
		registrationExchangeName,
		false,
		nil,
	)
	if err != nil {
		log.Printf("Error binding queue %s to exchange %s with key %s: %v", registrationQueueName, registrationExchangeName, registrationRoutingKey, err)
		return err
	}

	message := models.RegistrationSuccessMessage{
		Email:    email,
		Username: username,
		UserID:   userID,
	}

	messageBody, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshalling registration success message: %v", err)
		return err
	}

	err = ch.PublishWithContext(ctx,
		registrationExchangeName,
		registrationRoutingKey,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        messageBody,
		})
	if err != nil {
		log.Printf("Error publishing registration success message: %v", err)
		return err
	}

	log.Printf("Successfully published registration success message for %s", email)
	return nil
}
