// internal/infra/redpanda/producer.go
package redpanda

import (
	"time"

	"github.com/segmentio/kafka-go"
)

// NewProducer สร้าง kafka.Writer สำหรับ Redpanda
func NewProducer(brokers []string) *kafka.Writer {
	return &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Balancer:     &kafka.Hash{},
		RequiredAcks: kafka.RequireAll,
		BatchTimeout: 10 * time.Millisecond,
	}
}
