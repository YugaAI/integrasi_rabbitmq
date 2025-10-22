package handler

import (
	"log"
	"rabbitmq/consumer/service"
)

type ConsumerHandler struct {
	Service *service.ConsumerService
}

func NewConsumerHandler(svc *service.ConsumerService) *ConsumerHandler {
	return &ConsumerHandler{Service: svc}
}

// Memberikan callback function (func(body []byte)) untuk menangani isi pesan setiap kali ada pesan baru yang masuk dari queue.
func (h *ConsumerHandler) StartConsume() {
	h.Service.ConsumeMessages(func(body []byte) {
		log.Printf("Received message: %s", string(body))
	})
}
