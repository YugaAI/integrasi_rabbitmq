package service

import (
	"fmt"
	"log"

	"github.com/rabbitmq/amqp091-go"
)

type ConsumerService struct {
	Channel *amqp091.Channel
	Queue   string
}

func NewRabbitMQServiceConsumer(ch *amqp091.Channel, queue string) *ConsumerService {
	return &ConsumerService{Channel: ch, Queue: queue}
}

func (c *ConsumerService) ConsumeMessages(handlerFunc func([]byte)) error {
	msgs, err := c.Channel.Consume(
		c.Queue,
		"",
		true,  // auto-ack
		false, // exclusive
		false, // no-local
		false, // no-wait
		nil,
	)
	if err != nil {
		return fmt.Errorf("failed to start consuming: %w", err)
	}

	forever := make(chan bool)

	go func() {
		for msg := range msgs {
			handlerFunc(msg.Body)
		}
	}()

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever

	return nil
}
