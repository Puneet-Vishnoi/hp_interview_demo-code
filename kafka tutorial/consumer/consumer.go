package consumer

import (
	"context"
	"log"
	"time"

	"github.com/segmentio/kafka-go"
)

const (
	kafkaGroupID   = "user-consumer-group"
	kafkaPartition = 0
)

func StartKafkaConsumer(kafkaBrokers []string, kafkaTopic string) {
	// Create Kafka reader with manual commit enabled
	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:         kafkaBrokers,
		GroupID:         kafkaGroupID,
		Topic:           kafkaTopic,
		MinBytes:        1e3,  // 1KB
		MaxBytes:        10e6, // 10MB
		CommitInterval:  0,    // manual commit only
		StartOffset:     kafka.FirstOffset,
		ReadLagInterval: -1, // disable lag reporting
	})

	defer func() {
		log.Println("Closing Kafka reader...")
		reader.Close()
	}()

	log.Printf("Kafka consumer started on topic: %s, group: %s", kafkaTopic, kafkaGroupID)

	ctx := context.Background()

	for {
		msg, err := reader.ReadMessage(ctx)
		if err != nil {
			log.Printf("Failed to read message: %v", err)
			continue
		}

		// Simulate business logic
		log.Printf("Received: topic=%s partition=%d offset=%d key=%s value=%s",
			msg.Topic, msg.Partition, msg.Offset, string(msg.Key), string(msg.Value),
		)

		// TODO: Add real processing logic here (e.g. DB write, job trigger)
		time.Sleep(4 * time.Second)

		// Manual offset commit
		if err := reader.CommitMessages(ctx, msg); err != nil {
			log.Printf("Failed to commit offset %d: %v", msg.Offset, err)
		} else {
			log.Printf("Committed offset %d", msg.Offset)
		}
	}
}
