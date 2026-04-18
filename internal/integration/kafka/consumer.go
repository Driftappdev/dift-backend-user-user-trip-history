package infrakafka

import (
	"context"
	"errors"
	"log"

	"github.com/segmentio/kafka-go"
)

type Consumer struct {
	reader *kafka.Reader
}

func NewConsumer(brokers []string, groupID, topic string) *Consumer {
	return &Consumer{
		reader: kafka.NewReader(kafka.ReaderConfig{
			Brokers: brokers,
			GroupID: groupID,
			Topic:   topic,
		}),
	}
}

// ✅ รับ ctx จากภายนอก เพื่อให้หยุดได้
func (c *Consumer) Consume(
	ctx context.Context,
	handler func(context.Context, []byte) error,
) {
	for {
		select {
		case <-ctx.Done():
			log.Println("kafka consumer shutting down...")
			return
		default:
			msg, err := c.reader.ReadMessage(ctx)
			if err != nil {
				// ถ้า ctx ถูก cancel ไม่ต้อง log error
				if errors.Is(err, context.Canceled) {
					return
				}
				log.Println("kafka read error:", err)
				continue
			}

			if err := handler(ctx, msg.Value); err != nil {
				log.Println("handler error:", err)
			}
		}
	}
}

func (c *Consumer) Close() error {
	return c.reader.Close()
}
