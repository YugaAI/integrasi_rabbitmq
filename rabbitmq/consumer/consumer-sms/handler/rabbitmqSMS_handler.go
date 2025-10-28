package handler

import (
	"log"
	"rabbitmq/consumer/consumer-sms/service"
)

type ConsumerHandlerSMS struct {
	Service *service.ConsumerServiceSMS
}

func NewConsumerHandler(svc *service.ConsumerServiceSMS) *ConsumerHandlerSMS {
	return &ConsumerHandlerSMS{Service: svc}
}

// Memberikan callback function (func(body []byte)) untuk menangani isi pesan setiap kali ada pesan baru yang masuk dari queue.
func (h *ConsumerHandlerSMS) StartConsumeSMS() {
	h.Service.ConsumeMessagesSMS(func(body []byte) {
		log.Printf("Received message: %s", string(body))
	})
}
