package repository

import (
	"fmt"

	"github.com/rabbitmq/amqp091-go"
)

type RabbitRepository struct {
	Channel *amqp091.Channel
}

func NewRabbitRepository(ch *amqp091.Channel) *RabbitRepository {
	return &RabbitRepository{
		Channel: ch,
	}
}

// Setup khusus untuk Producer (declare exchange & queue)
func (r *RabbitRepository) SetupConsumer(exchange, queue, routingKey string) error {
	if err := r.Channel.ExchangeDeclare(
		exchange,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		fmt.Errorf("failed to declare exchange: %w", err)
	}

	q, err := r.Channel.QueueDeclare(
		queue,
		true,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		fmt.Errorf("failed to declare queue: %w", err)
	}

	if err := r.Channel.QueueBind(
		q.Name,
		routingKey,
		exchange,
		false,
		nil); err != nil {
		fmt.Errorf("failed to bind queue: %w", err)
	}
	return nil
}
