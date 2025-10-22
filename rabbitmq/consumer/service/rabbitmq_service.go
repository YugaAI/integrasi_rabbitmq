package service

import (
	"fmt"
	"log"

	"github.com/rabbitmq/amqp091-go"
)

type ConsumerService struct {
	Channel *amqp091.Channel //jalur komunikasi antara RabbitMQ server dan client
	Queue   string           //nama queue yang akan diambil
}

// membuat instance RabbitMQService baru untuk dipanggil di handler
func NewRabbitMQServiceConsumer(ch *amqp091.Channel, queue string) *ConsumerService {
	return &ConsumerService{Channel: ch, Queue: queue}
}

// membuat function untuk menangkap pesan dari queue
func (c *ConsumerService) ConsumeMessages(handlerFunc func([]byte)) error {
	msgs, err := c.Channel.Consume(
		c.Queue, //nama queue yang akan diambil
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

	// membuat goroutine untuk menangkap pesan
	forever := make(chan bool)

	go func() {
		for msg := range msgs {
			handlerFunc(msg.Body)
		}
	}()

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever //menahan program agar tidak berhenti, karena goroutine consumer tetap jalan di background.
	//Kalau tidak ada ini, fungsi akan selesai dan consumer akan berhenti langsung
	
	return nil
}
