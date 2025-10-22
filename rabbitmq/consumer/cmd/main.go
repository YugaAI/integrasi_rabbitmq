package main

import (
	"log"
	"rabbitmq/consumer/handler"
	"rabbitmq/consumer/repository"
	"rabbitmq/consumer/service"
	"rabbitmq/infrastructure"
)

func main() {
	rabbitURL := "amqp://userYuga:@testingACIYuga123!@devclmq.asuransiciputra.com:5653/mq_rnd_yuga"
	exchange := "notifikasi"
	queue := "email"
	routingKey := "email"

	rabbitMQ := infrastructure.NewConfigRabbitMQ(rabbitURL)
	//defer rabbitMQ.Close()

	repo := repository.NewRabbitRepository(rabbitMQ.Channel)
	if err := repo.SetupConsumer(exchange, queue, routingKey); err != nil {
		log.Fatalf("Failed to setup exchange and queue: %v", err)
	}

	svc := service.NewRabbitMQServiceConsumer(rabbitMQ.Channel, queue)
	h := handler.NewConsumerHandler(svc)

	h.StartConsume()
}
