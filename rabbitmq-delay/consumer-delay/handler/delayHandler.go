package handler

import (
	"log"
	"rabbitmq-delay/consumer-delay/service"
)

type ConsumerHandlerDelay struct {
	Service *service.ConsumerServiceDelay
}

func NewConsumerHandler(svc *service.ConsumerServiceDelay) *ConsumerHandlerDelay {
	return &ConsumerHandlerDelay{Service: svc}
}

// Memberikan callback function (func(body []byte)) untuk menangani isi pesan setiap kali ada pesan baru yang masuk dari queue.
func (h *ConsumerHandlerDelay) StartConsumeDelay() {
	err := h.Service.ConsumeMessagesDelay(func(body []byte) {
		log.Printf("Received message: %s", string(body))
	})
	if err != nil {
		log.Fatalf("Failed to consume message: %v", err)
	}
}
