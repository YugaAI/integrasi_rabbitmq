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

func (h *ConsumerHandler) StartConsume() {
	h.Service.ConsumeMessages(func(body []byte) {
		log.Printf("Received message: %s", string(body))
	})
}
