package infrastructure

import (
	"log"

	"github.com/rabbitmq/amqp091-go"
)

type ConfigRabbitMQ struct {
	Connection *amqp091.Connection //koneksi utama ke RabbitMQ server.
	Channel    *amqp091.Channel    //saluran komunikasi dalam koneksi RabbitMQ tempat publish dan consume dilakukan.
}

func NewConfigRabbitMQ(url string) *ConfigRabbitMQ {
	conn, err := amqp091.Dial(url) //membuka koneksi TCP ke RabbitMQ menggunakan URL
	if err != nil {
		log.Fatalf("failed to connect to RabbitMQ: %v", err)
	}

	ch, err := conn.Channel() //membuka channel baru dari koneksi yang sudah dibuat.
	if err != nil {
		log.Fatalf("failed to open a channel: %v", err)
	}

	log.Println("Connected to RabbitMQ!")
	return &ConfigRabbitMQ{Connection: conn, Channel: ch}
}

// menutup koneksi dan channel dengan aman ketika aplikasi berhenti.
func (r *ConfigRabbitMQ) Close() {
	if r.Channel != nil {
		r.Channel.Close()
	}
	if r.Connection != nil {
		r.Connection.Close()
	}
}
