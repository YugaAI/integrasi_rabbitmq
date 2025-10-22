package repository

import (
	"fmt"

	"github.com/rabbitmq/amqp091-go"
)

type RabbitRepository struct {
	Channel *amqp091.Channel //jalur komunikasi antara RabbitMQ server dan client
}

// Mengembalikan instance RabbitRepository yang berisi channel aktif.
func NewRabbitRepository(ch *amqp091.Channel) *RabbitRepository {
	return &RabbitRepository{
		Channel: ch,
	}
}

// Setup khusus untuk Producer (declare exchange & queue)
func (r *RabbitRepository) SetupProducer(exchange, queue, routingKey string) error {
	// Membuat atau memastikan Exchange terdaftar di RabbitMQ
	if err := r.Channel.ExchangeDeclare(
		exchange,
		"direct", // jenis exchange direct, topic, fanout, headers
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		fmt.Errorf("failed to declare exchange: %w", err)
	}

	// Membuat atau memastikan Queue terdaftar di RabbitMQ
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

	//Menghubungkan (bind) queue ke exchange menggunakan routingKey.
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
