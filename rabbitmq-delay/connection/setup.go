package connection

import (
	"fmt"
	"log"

	"github.com/rabbitmq/amqp091-go"
)

type RabbitRepository struct {
	Channel *amqp091.Channel //jalur komunikasi antara RabbitMQ server dan client
}

func NewRabbitRepositoryDelay(ch *amqp091.Channel) *RabbitRepository {
	return &RabbitRepository{
		Channel: ch,
	}
}
func (r *RabbitRepository) SetupExchangeQueueDelay(exchange, queue, routingKey string) error {
	log.Println("Declaring to ", exchange)
	// Membuat atau memastikan Exchange terdaftar di RabbitMQ
	if err := r.Channel.ExchangeDeclare(
		exchange,
		"x-delayed-message", // jenis exchange direct, topic, fanout, headers
		true,
		false,
		false,
		false,
		amqp091.Table{
			"x-delayed-type": "direct",
		},
	); err != nil {
		fmt.Errorf("failed to declare exchange: %w", err)
	}

	log.Println("Declaring to ", queue)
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

	log.Println("Binding to ", queue)
	//Menghubungkan (bind) queue ke exchange menggunakan routingKey.
	if err := r.Channel.QueueBind(
		q.Name,
		routingKey,
		exchange,
		false,
		nil); err != nil {
		fmt.Errorf("failed to bind queue: %w", err)
	}
	log.Println("Queue and Exchange are ready!")
	return nil
}
