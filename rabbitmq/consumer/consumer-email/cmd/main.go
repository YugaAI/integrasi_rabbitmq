package main

import (
	"log"
	"rabbitmq/consumer/consumer-email/handler"
	"rabbitmq/consumer/consumer-email/service"
	"rabbitmq/infrastructure"
)

func main() {
	rabbitURL := "amqp://userYuga:@testingACIYuga123!@devclmq.asuransiciputra.com:5653/mq_rnd_yuga"
	exchange := "notifikasi"

	//Email
	rabbitMQ := infrastructure.NewConfigRabbitMQ(rabbitURL)
	repoEmail := infrastructure.NewRabbitRepositoryEmail(rabbitMQ.Channel)
	if err := repoEmail.SetupExchangeQueue(exchange, "email", "email"); err != nil {
		log.Fatalf("Failed to setup exchange and queue: %v", err)
	}
	svcEmail := service.NewRabbitMQServiceConsumerEmail(rabbitMQ.Channel, "email")
	h := handler.NewConsumerHandler(svcEmail)

	h.StartConsumeEmail()
}
