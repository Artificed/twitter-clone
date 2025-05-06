package main

import (
	"github.com/Acad600-TPA/WEB-PL-242/services/message-service/internal/consumer"
	mq "github.com/Acad600-TPA/WEB-PL-242/services/message-service/pkg"
)

func main() {
	mq.InitRabbitMQ()
	defer mq.CloseRabbitMQConnection()

	go consumer.StartVerificationConsumer()
	go consumer.StartRegistrationConsumer()
	go consumer.StartNotificationEmailConsumer()

	select {}
}