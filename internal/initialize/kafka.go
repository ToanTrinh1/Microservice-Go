package initialize

import (
	"log"
	"time"

	"github.com/gunk2/go-base/pkg/settings"
	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/compress"
)

func InitKafka(cfg settings.KafkaSetting, serverMode string) *kafka.Writer {
	brokers := cfg.Brokers
	if len(brokers) == 0 {
		if serverMode == "dev" {
			brokers = []string{"localhost:9093"}
		} else {
			brokers = []string{"kafka:9092"}
		}
	}

	topic := cfg.Topic
	if topic == "" {
		topic = "otp-auth-topic"
	}

	producer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		Compression:  compress.Snappy,
		BatchSize:    100,
		BatchTimeout: 10 * time.Millisecond,
		MaxAttempts:  3,
		RequiredAcks: kafka.RequireOne,
	}

	log.Printf("Kafka producer initialized successfully - Brokers: %v, Topic: %s", brokers, topic)
	return producer
}

func CloseKafka(producer *kafka.Writer) {
	if producer != nil {
		if err := producer.Close(); err != nil {
			log.Printf("Failed to close kafka producer: %v", err)
		} else {
			log.Println("Kafka producer closed successfully")
		}
	}
}
