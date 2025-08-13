package main

import (
	"log"
	"net/http"

	consumer "github.com/Puneet-Vishnoi/kfka-tutorial/consumer"
	produer "github.com/Puneet-Vishnoi/kfka-tutorial/producer"
	"github.com/gin-gonic/gin"
)

const (
	kafkaBroker = "localhost:9092"
	kafkaTopic  = "test-topic"
)

var kafkaBrokers = []string{
	"localhost:9092",
	"localhost:9093",
	"localhost:9094",
}

func main() {
	// Init producer and start consumer
	produer.InitProducer(kafkaBrokers, kafkaTopic)
	consumer.StartKafkaConsumer(kafkaBrokers, kafkaTopic)

	router := gin.Default()

	router.POST("/produce", func(c *gin.Context) {
		type MessageRequest struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		}
		var req MessageRequest
		if err := c.BindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
			return
		}
		if err := produer.ProduceMessage(req.Key, req.Value); err != nil {
			log.Println("Produce error:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "message sent"})
	})

	router.Run(":8080")
}
