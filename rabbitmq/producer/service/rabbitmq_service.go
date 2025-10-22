package service

import (
	"fmt"
	"log"

	"github.com/goccy/go-json"
	"github.com/rabbitmq/amqp091-go"
)

type RabbitRepository interface {
	SetupExchangeAndQueue(exchangeName, queueName, routingKey string) error
}
type RabbitMQService struct {
	Channel    *amqp091.Channel
	Exchange   string
	RoutingKey string
}

func NewRabbitMQService(ch *amqp091.Channel, exchange, routingKey string) *RabbitMQService {
	return &RabbitMQService{
		Channel:    ch,
		Exchange:   exchange,
		RoutingKey: routingKey,
	}
}
func (p *RabbitMQService) PublishMessage(payload interface{}) error {
	if p.Channel == nil {
		return fmt.Errorf("channel is nil")
	}
	if p.Channel.IsClosed() {
		return fmt.Errorf("channel is closed")
	}
	log.Printf("Publishing message: %v", payload)
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	err = p.Channel.Publish(
		p.Exchange,
		p.RoutingKey,
		false,
		false,
		amqp091.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	return nil
}
