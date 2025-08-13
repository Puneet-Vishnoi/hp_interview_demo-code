package produer

import (
	"context"
	"time"

	"github.com/segmentio/kafka-go"
)

var writer *kafka.Writer

func InitProducer(brokers []string, topic string) {
	writer = kafka.NewWriter(kafka.WriterConfig{
		Brokers:          brokers,
		Topic:            topic,
		RequiredAcks:     int(kafka.RequireAll),
		Balancer:         &kafka.LeastBytes{},
		BatchSize:        100,
		BatchTimeout:     1 * time.Second,
		Async:            true,
		QueueCapacity:    1000,
		CompressionCodec: kafka.Snappy.Codec(),
	})
}

func ProduceMessage(key, value string) error {
	err := writer.WriteMessages(context.Background(),
		kafka.Message{
			Key:   []byte(key),
			Value: []byte(value),
		})
	return err
}
