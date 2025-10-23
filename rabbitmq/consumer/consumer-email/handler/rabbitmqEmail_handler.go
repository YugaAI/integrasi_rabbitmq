package handler

import (
	"log"
	"rabbitmq/consumer/consumer-email/service"
)

type ConsumerHandlerEmail struct {
	Service *service.ConsumerServiceEmail
}

func NewConsumerHandler(svc *service.ConsumerServiceEmail) *ConsumerHandlerEmail {
	return &ConsumerHandlerEmail{Service: svc}
}

// Memberikan callback function (func(body []byte)) untuk menangani isi pesan setiap kali ada pesan baru yang masuk dari queue.
func (h *ConsumerHandlerEmail) StartConsume() {
	h.Service.ConsumeMessagesEmail(func(body []byte) {
		log.Printf("Received message: %s", string(body))
	})
}
