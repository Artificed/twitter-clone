package services

import (
	"context"
	"encoding/json"
	"log"

	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/internal/models"
	"github.com/Acad600-TPA/WEB-PL-242/services/chat-service/pkg/mq"
	amqp "github.com/rabbitmq/amqp091-go"
)

var ctx = context.Background()

func SendNotificationToEmailQueue(
	notification *models.Notification,
	receiverEmail, receiverName string,
	senderName, senderUsername, senderProfileURL string,
) error {
	log.Printf("Preparing to send notification %s for %s to email queue", notification.ID, receiverEmail)

	ch, err := mq.GetRabbitMQChannel()
	if err != nil {
		log.Printf("Error getting RabbitMQ channel for notification %s: %v", notification.ID, err)
		return err
	}
	defer func() {
		if err := ch.Close(); err != nil {
			log.Printf("Error closing RabbitMQ channel for notification %s: %v", notification.ID, err)
		}
	}()

	exchangeName := "notification_exchange" 
	routingKey := "notification.email"      
	queueName := "email_notification_queue" 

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

	// Bind the queue to the exchange
	err = ch.QueueBind(
		queueName,
		routingKey,
		exchangeName,
		false, // noWait
		nil,   // arguments
	)
	if err != nil {
		log.Printf("Error binding queue %s to exchange %s with key %s: %v", queueName, exchangeName, routingKey, err)
	}

	message := models.NotificationMessage{
		NotificationID:   notification.ID,
		ReceiverID:       notification.ReceiverID,
		ReceiverEmail:    receiverEmail,
		ReceiverName:     receiverName,
		SenderID:         notification.SenderID,
		SenderName:       senderName,
		SenderUsername:   senderUsername,
		SenderProfileURL: senderProfileURL,
		NotificationType: notification.Type,
		Message:          notification.Message,
		ThreadID:         notification.ThreadID,
		CommunityID:      notification.CommunityID,
		Timestamp:        notification.CreatedAt, 
	}

	messageBody, err := json.Marshal(message)
	if err != nil {
		log.Printf("Error marshalling notification message for %s (NotifID: %s): %v", receiverEmail, notification.ID, err)
		return err 
	}

	err = ch.PublishWithContext(ctx,
		exchangeName,
		routingKey,
		false, 
		false, 
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         messageBody,
			DeliveryMode: amqp.Persistent, 
		})
	if err != nil {
		log.Printf("Error publishing notification message for %s (NotifID: %s): %v", receiverEmail, notification.ID, err)
		return err
	}

	log.Printf("Successfully published notification message for %s (NotifID: %s) to queue %s", receiverEmail, notification.ID, queueName)
	return nil
}