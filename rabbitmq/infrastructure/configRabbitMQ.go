package infrastructure

import (
	"log"

	"github.com/rabbitmq/amqp091-go"
)

type ConfigRabbitMQ struct {
	Connection *amqp091.Connection
	Channel    *amqp091.Channel
}

func NewConfigRabbitMQ(url string) *ConfigRabbitMQ {
	conn, err := amqp091.Dial(url)
	if err != nil {
		log.Fatalf("failed to connect to RabbitMQ: %v", err)
	}
	//defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		log.Fatalf("failed to open a channel: %v", err)
	}
	//defer ch.Close()
	log.Println("Connected to RabbitMQ!")
	return &ConfigRabbitMQ{Connection: conn, Channel: ch}
}

func (r *ConfigRabbitMQ) Close() {
	if r.Channel != nil {
		r.Channel.Close()
	}
	if r.Connection != nil {
		r.Connection.Close()
	}
}
