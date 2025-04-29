package consumer

import (
	"encoding/json"
	"log"

	"github.com/Acad600-TPA/WEB-PL-242/services/message-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/message-service/internal/services"
	mq "github.com/Acad600-TPA/WEB-PL-242/services/message-service/pkg"
)

const (
	registrationQueueName    = "registration_success_queue"
	registrationExchangeName = "registration_exchange"
	registrationRoutingKey   = "registration.success"
	registrationConsumerTag  = "registration-consumer"
)

func StartRegistrationConsumer() {
	ch, err := mq.GetRabbitMQChannel()
	if err != nil {
		log.Fatalf("Failed to get RabbitMQ channel for registration consumer: %v", err)
		return
	}

	log.Printf("Declaring exchange (%s) and queue (%s)", registrationExchangeName, registrationQueueName)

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
		log.Fatalf("Failed to declare exchange %s: %v", registrationExchangeName, err)
	}

	q, err := ch.QueueDeclare(
		registrationQueueName,
		true,
		false,
		false,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to declare queue %s: %v", registrationQueueName, err)
	}

	err = ch.QueueBind(
		q.Name,
		registrationRoutingKey,
		registrationExchangeName,
		false,
		nil,
	)
	if err != nil {
		log.Fatalf("Failed to bind queue %s to exchange %s with key %s: %v", q.Name, registrationExchangeName, registrationRoutingKey, err)
	}

	log.Printf("Setting QoS for registration consumer")
	err = ch.Qos(
		1,
		0,
		false,
	)
	if err != nil {
		log.Fatalf("Failed to set QoS: %v", err)
	}

	log.Printf("Starting consumer for registration queue '%s'", q.Name)
	msgs, err := ch.Consume(
		q.Name,
		registrationConsumerTag,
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
			log.Printf("Received a registration success message: %s", d.Body)
			var message models.RegistrationSuccessMessage

			err := json.Unmarshal(d.Body, &message)
			if err != nil {
				log.Printf("Error unmarshalling registration success message: %v. Rejecting message.", err)
				d.Reject(false)
				continue
			}

			err = services.SendRegistrationSuccessEmail(message.Email, message.Username)
			if err != nil {
				log.Printf("Error processing registration success message for %s: %v. Nacking message.", message.Email, err)
				d.Nack(false, false)
			} else {
				log.Printf("Successfully processed registration success message for %s. Acking.", message.Email)
				d.Ack(false)
			}
		}
	}()

	log.Printf(" [*] Waiting for registration success messages. To exit press CTRL+C")
	<-forever
}
