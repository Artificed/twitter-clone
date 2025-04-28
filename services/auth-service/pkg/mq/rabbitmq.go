package mq

import (
	"fmt"
	"log"

	"github.com/Acad600-TPA/WEB-PL-242/services/auth-service/config"
	amqp "github.com/rabbitmq/amqp091-go"
)

var conn *amqp.Connection

func failOnError(err error, msg string) {
	if err != nil {
		log.Panicf("%s: %s", msg, err)
	}
}

func InitRabbitMQ() {
	cfg := config.GetInstance()

	rabbitmqURL := fmt.Sprintf("amqp://%s:%s@%s:%s/",
		cfg.RabbitMQUsername,
		cfg.RabbitMQPassword,
		cfg.RabbitMQHost,
		cfg.RabbitMQPort,
	)

	var err error
	conn, err = amqp.Dial(rabbitmqURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	log.Println("Successfully connected to RabbitMQ")

	// go func() {
	// 	<-conn.NotifyClose(make(chan *amqp.Error))
	// 	log.Println("RabbitMQ connection closed. Attempting to reconnect...")
	// 	// Implement reconnection logic here
	// }()
}

func GetRabbitMQChannel() (*amqp.Channel, error) {
	if conn == nil || conn.IsClosed() {
		log.Println("RabbitMQ connection is not open. Attempting to reconnect...")
		InitRabbitMQ()
		if conn == nil || conn.IsClosed() {
			return nil, amqp.ErrClosed
		}
	}

	ch, err := conn.Channel()
	if err != nil {
		log.Printf("Failed to open a channel: %v", err)
		return nil, err
	}
	return ch, nil
}

func CloseRabbitMQConnection() {
	if conn != nil && !conn.IsClosed() {
		err := conn.Close()
		if err != nil {
			log.Printf("Error closing RabbitMQ connection: %v", err)
		} else {
			log.Println("RabbitMQ connection closed successfully.")
		}
	}
}
