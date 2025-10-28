package handler

import (
	"github.com/gin-gonic/gin"
)

// kontrak untuk layer service yang bisa mengirim pesan
type RabbitMQService interface {
	PublishMessage(payload interface{}) error
}

type RabbitmqHandler struct {
	*gin.Engine
	service RabbitMQService //dependency ke service layer yang akan menangani logika publish.
}

func NewRabbitmqHandlerEmail(r *gin.Engine, service RabbitMQService) {
	handler := &RabbitmqHandler{service: service}
	r.POST("/publish/email", handler.PublishEmail)
}

func NewRabbitmqHandlerRetry(r *gin.Engine, service RabbitMQService) {
	handler := &RabbitmqHandler{service: service}
	r.POST("/publish/retry", handler.PublishEmail)
}

func NewRabbitmqHandlerSMS(r *gin.Engine, service RabbitMQService) {
	handler := &RabbitmqHandler{service: service}
	r.POST("/publish/sms", handler.PublishSMS)
}

func (h *RabbitmqHandler) PublishEmail(c *gin.Context) {
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.PublishMessage(payload); err != nil {
		c.JSON(500, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(200, gin.H{"status": "message published successfully"})
}

func (h *RabbitmqHandler) PublishSMS(c *gin.Context) {
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
		return
	}

	if err := h.service.PublishMessage(payload); err != nil {
		c.JSON(500, gin.H{"error": err.Error()})
		return
	}

	c.JSON(200, gin.H{"status": "message published successfully"})
}
