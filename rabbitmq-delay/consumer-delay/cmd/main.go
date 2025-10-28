package main

import (
	"log"
	"rabbitmq-delay/connection"
	"rabbitmq-delay/consumer-delay/handler"
	"rabbitmq-delay/consumer-delay/service"
)

func main() {
	rabbitURL := "amqp://userYuga:@testingACIYuga123!@devclmq.asuransiciputra.com:5653/mq_rnd_yuga"
	exchange := "delay"

	rabbitMQ := connection.NewConfigRabbitMQ(rabbitURL)
	repoDelay := connection.NewRabbitRepositoryDelay(rabbitMQ.Channel)
	if err := repoDelay.SetupExchangeQueueDelay(exchange, "payment", "payment"); err != nil {
		log.Fatalf("Failed to setup exchange and queue: %v", err)
	}
	svcDelay := service.NewRabbitMQServiceConsumerDelay(rabbitMQ.Channel, "payment")
	h := handler.NewConsumerHandler(svcDelay)

	h.StartConsumeDelay()
}
