package main

import (
	"fmt"
	"rabbitmq/consumer/consumer-sms/handler"
	"rabbitmq/consumer/consumer-sms/service"
	"rabbitmq/infrastructure"
)

func main() {
	rabbitURL := "amqp://userYuga:@testingACIYuga123!@devclmq.asuransiciputra.com:5653/mq_rnd_yuga"
	exchange := "notifikasi"

	rabbitMQ := infrastructure.NewConfigRabbitMQ(rabbitURL)
	repoSMS := infrastructure.NewRabbitRepositorySMS(rabbitMQ.Channel)
	if err := repoSMS.SetupExchangeQueue(exchange, "sms", "sms"); err != nil {
		fmt.Println(err)
	}
	svcSMS := service.NewRabbitMQServiceConsumerSMS(rabbitMQ.Channel, "sms")
	h := handler.NewConsumerHandler(svcSMS)

	h.StartConsumeSMS()
}
