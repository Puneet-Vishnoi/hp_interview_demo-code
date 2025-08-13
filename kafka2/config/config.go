package config

import (
	"log"
	"os"
	"strconv"
	"time"
)

type AppConfig struct {
	TopicName     string
	DLQTopic      string
	Brokers       string
	GroupID       string
	MaxRetry      int
	RetryInterval time.Duration
}

func LoadConfig() AppConfig {
	// Parse max retry
	maxRetry, err := strconv.Atoi(os.Getenv("KAFKA_MAX_RETRY"))
	if err != nil {
		log.Fatalf("Invalid value for KAFKA_MAX_RETRY: %v", err)
	}

	// Parse retry interval
	retryIntervalStr := os.Getenv("KAFKA_RETRY_INTERVAL")
	retryInterval, err := time.ParseDuration(retryIntervalStr)
	if err != nil {
		log.Fatalf("Invalid value for KAFKA_RETRY_INTERVAL: %v", err)
	}

	return AppConfig{
		TopicName:     os.Getenv("KAFKA_TOPIC"),
		DLQTopic:      os.Getenv("KAFKA_DLQ_TOPIC"),
		Brokers:       os.Getenv("KAFKA_BROKERS"),
		GroupID:       os.Getenv("KAFKA_GROUP_ID"),
		MaxRetry:      maxRetry,
		RetryInterval: retryInterval,
	}
}
