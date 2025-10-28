package service

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/rabbitmq/amqp091-go"
)

type RabbitMQService struct {
	Channel    *amqp091.Channel
	Exchange   string
	RoutingKey string
}

// membuat instance RabbitMQService baru untuk dipanggil di handler
func NewRabbitMQServiceDelay(ch *amqp091.Channel, exchange, routingKey string) *RabbitMQService {
	return &RabbitMQService{
		Channel:    ch,
		Exchange:   exchange,
		RoutingKey: routingKey,
	}
}
func (p *RabbitMQService) PublishMessage(payload interface{}) error {
	//Mengecek dulu apakah Channel kosong (nil) atau sudah ditutup
	if p.Channel == nil {
		return fmt.Errorf("channel is nil")
	}
	if p.Channel.IsClosed() {
		return fmt.Errorf("channel is closed")
	}

	log.Printf("Publishing message: %v", payload)
	body, err := json.Marshal(payload) //mengubah data (payload) menjadi format JSON dan dikirim ke RabbitMQ kedalam bentuk []byte
	if err != nil {
		return fmt.Errorf("failed to marshal payload: %w", err)
	}

	err = p.Channel.Publish(
		p.Exchange,   //nama exchange tujuan
		p.RoutingKey, //routing key untuk menentukan queue
		false,        //abaikan jika tidak ada queue cocok
		false,        //abaikan jika tidak ada exchange cocok
		amqp091.Publishing{ //isi pesan (body, content-type, headers, dsb)
			ContentType: "application/json",
			Headers: amqp091.Table{
				"x-delay": int32(5000),
			},
			Body: body,
		},
	)
	if err != nil {
		return fmt.Errorf("failed to publish message: %w", err)
	}

	return nil
}
