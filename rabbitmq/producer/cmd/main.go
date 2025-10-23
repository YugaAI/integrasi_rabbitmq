package main

import (
	"log"
	"rabbitmq/infrastructure"
	"rabbitmq/producer/handler"
	"rabbitmq/producer/service"

	"github.com/gin-gonic/gin"
)

func main() {
	rabbitURL := "amqp://userYuga:@testingACIYuga123!@devclmq.asuransiciputra.com:5653/mq_rnd_yuga"
	exchangeName := "notifikasi"

	rabbitMQ := infrastructure.NewConfigRabbitMQ(rabbitURL)
	//Email
	repo := infrastructure.NewRabbitRepositoryNotifikasi(rabbitMQ.Channel)
	if errEmail := repo.SetupExchangeQueue(exchangeName, "email", "email"); errEmail != nil {
		log.Fatalf("Failed to setup exchange and queue: %v", errEmail)
	}
	if errSMS := repo.SetupExchangeQueue(exchangeName, "sms", "sms"); errSMS != nil {
		log.Fatalf("Failed to setup exchange and queue: %v", errSMS)
	}
	svcEmail := service.NewRabbitMQService(rabbitMQ.Channel, exchangeName, "email")
	svcSMS := service.NewRabbitMQService(rabbitMQ.Channel, exchangeName, "sms")
	r := gin.Default()
	handler.NewRabbitmqHandlerEmail(r, svcEmail) //endpoint untuk publish email
	handler.NewRabbitmqHandlerSMS(r, svcSMS)     //endpoint untuk publish sms
	r.Run(":8080")
}
