package main

import (
	"log"
	"rabbitmq-delay/connection"
	"rabbitmq-delay/producer-delay/handler"
	"rabbitmq-delay/producer-delay/service"

	"github.com/gin-gonic/gin"
)

func main() {
	rabbitURL := "amqp://userYuga:@testingACIYuga123!@devclmq.asuransiciputra.com:5653/mq_rnd_yuga"
	exchangeName := "delay"

	rabbitMQ := connection.NewConfigRabbitMQ(rabbitURL)

	repo := connection.NewRabbitRepositoryDelay(rabbitMQ.Channel)
	if err := repo.SetupExchangeQueueDelay(exchangeName, "payment", "payment"); err != nil {
		log.Fatalf("Failed to setup exchange and queue: %v", err)
	}
	svc := service.NewRabbitMQServiceDelay(rabbitMQ.Channel, exchangeName, "payment")
	r := gin.Default()
	handler.NewRabbitmqHandlerDelay(r, svc)

	r.Run(":8080")
}
