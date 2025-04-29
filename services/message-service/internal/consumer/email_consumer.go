package consumer

import (
	"encoding/json"
	"log"

	"github.com/Acad600-TPA/WEB-PL-242/services/message-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/message-service/internal/services"
	mq "github.com/Acad600-TPA/WEB-PL-242/services/message-service/pkg"
)

const (
	queueName    = "email_queue"
	exchangeName = "verification_exchange"
	routingKey   = "verification.email"
	consumerTag  = "email-consumer"
)

func StartVerificationConsumer() {
	ch, err := mq.GetRabbitMQChannel()
	if err != nil {
		log.Fatalf("Failed to get RabbitMQ channel for consumer: %v", err)
		return
	}

	log.Printf("Declaring exchange (%s) and queue (%s)", exchangeName, queueName)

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
		log.Fatalf("Failed to declare exchange %s: %v", exchangeName, err)
	}

	q, err := ch.QueueDeclare(
		queueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to declare queue %s: %v", queueName, err)
	}

	err = ch.QueueBind(
		q.Name,
		routingKey,
		exchangeName,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to bind queue %s to exchange %s with key %s: %v", q.Name, exchangeName, routingKey, err)
	}

	log.Printf("Setting QoS")
	err = ch.Qos(
		1,
		0,
		false,
	)
	if err != nil {
		log.Fatalf("Failed to set QoS: %v", err)
	}

	log.Printf("Starting consumer for queue '%s'", q.Name)
	msgs, err := ch.Consume(
		q.Name,
		consumerTag,
		false,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to register a consumer: %v", err)
	}

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			log.Printf("Received a message: %s", d.Body)
			var message models.VerificationMessage

			err := json.Unmarshal(d.Body, &message)
			if err != nil {
				log.Printf("Error unmarshalling message: %v. Rejecting message.", err)
				d.Reject(false)
				continue
			}

			err = services.SendVerificationEmail(message.Email, message.VerificationCode)
			if err != nil {
				log.Printf("Error processing message for %s: %v. Nacking message.", message.Email, err)
				d.Nack(false, false)
			} else {
				log.Printf("Successfully processed message for %s. Acking.", message.Email)
				d.Ack(false)
			}
		}
	}()

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever
}
