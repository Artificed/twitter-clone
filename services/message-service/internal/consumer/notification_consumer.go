package consumer

import (
	"encoding/json"
	"log"

	"github.com/Acad600-TPA/WEB-PL-242/services/message-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/message-service/internal/services"
	mq "github.com/Acad600-TPA/WEB-PL-242/services/message-service/pkg" 
)

const (
	notificationQueueName    = "email_notification_queue" 
	notificationExchangeName = "notification_exchange"    
	notificationRoutingKey   = "notification.email"       
	notificationConsumerTag  = "notification-email-consumer"
)

func StartNotificationEmailConsumer() { 
	ch, err := mq.GetRabbitMQChannel()
	if err != nil {
		log.Fatalf("Failed to get RabbitMQ channel for notification consumer: %v", err)
		return 
	}

	log.Printf("Declaring exchange (%s) and queue (%s) for notifications", notificationExchangeName, notificationQueueName)

	err = ch.ExchangeDeclare(
		notificationExchangeName, 
		"direct",                 
		true,                     
		false,                    
		false,                    
		false,                    
		nil,                      
	)
	if err != nil {
		log.Fatalf("Failed to declare exchange %s: %v", notificationExchangeName, err)
	}

	q, err := ch.QueueDeclare(
		notificationQueueName,
		true,                 
		false,                
		false,                
		false,                
		nil,                  
	)
	if err != nil {
		log.Fatalf("Failed to declare queue %s: %v", notificationQueueName, err)
	}

	err = ch.QueueBind(
		q.Name,                   
		notificationRoutingKey,   
		notificationExchangeName, 
		false,                    
		nil,                      
	)
	if err != nil {
		log.Fatalf("Failed to bind queue %s to exchange %s with key %s: %v", q.Name, notificationExchangeName, notificationRoutingKey, err)
	}

	log.Printf("Setting QoS for notification consumer")
	err = ch.Qos(
		1,     
		0,    
		false,
	)
	if err != nil {
		log.Fatalf("Failed to set QoS: %v", err)
	}

	log.Printf("Starting notification consumer for queue '%s'", q.Name)
	msgs, err := ch.Consume(
		q.Name,                 
		notificationConsumerTag, 
		false,                   
		false,                   
		false,                  
		false,                   
		nil,                     
	)
	if err != nil {
		log.Fatalf("Failed to register a notification consumer: %v", err)
	}

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			log.Printf("Received a notification message: %s", d.Body)
			var message models.NotificationMessage 

			err := json.Unmarshal(d.Body, &message)
			if err != nil {
				log.Printf("Error unmarshalling notification message: %v. Rejecting message.", err)
				if err := d.Reject(false); err != nil {
					log.Printf("Failed to reject message: %v", err)
				}
				continue 
			}

			err = services.ProcessAndSendNotificationEmail(&message) 
			if err != nil {
				log.Printf("Error processing notification message for %s (NotifID: %s): %v. Nacking message.", message.ReceiverEmail, message.NotificationID, err)
				if err := d.Nack(false, false); err != nil {
					log.Printf("Failed to nack message: %v", err)
				}
			} else {
				log.Printf("Successfully processed notification message for %s (NotifID: %s). Acking.", message.ReceiverEmail, message.NotificationID)
				if err := d.Ack(false); err != nil {
					log.Printf("Failed to ack message: %v", err)
				}
			}
		}
		log.Printf("Notification consumer message channel closed. Exiting goroutine.")
	}()

	log.Printf(" [*] Notification email consumer waiting for messages. To exit press CTRL+C")
	<-forever 
	log.Printf("Notification email consumer shutting down.")
}
