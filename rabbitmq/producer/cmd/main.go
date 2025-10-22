package main

import (
	"log"
	"rabbitmq/infrastructure"
	"rabbitmq/producer/handler"
	"rabbitmq/producer/repository"
	"rabbitmq/producer/service"

	"github.com/gin-gonic/gin"
)

func main() {
	rabbitURL := "amqp://userYuga:@testingACIYuga123!@devclmq.asuransiciputra.com:5653/mq_rnd_yuga"
	exchangeName := "notifikasi"
	queueName := "email"
	routingKey := "email"
	rabbitMQ := infrastructure.NewConfigRabbitMQ(rabbitURL)
	//defer rabbitMQ.Close()

	repo := repository.NewRabbitRepository(rabbitMQ.Channel)
	if err := repo.SetupProducer(exchangeName, queueName, routingKey); err != nil {
		log.Fatalf("Failed to setup exchange and queue: %v", err)
	}

	svc := service.NewRabbitMQService(rabbitMQ.Channel, exchangeName, routingKey)

	r := gin.Default()

	handler.NewRabbitmqHandler(r, svc)
	r.Run(":8080")
}
