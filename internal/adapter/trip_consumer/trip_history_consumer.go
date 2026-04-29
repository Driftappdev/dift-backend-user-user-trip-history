// internal/adapter/kafka/trip_history_consumer.go
package kafka

import (
	"context"

	"dift_userinfo_go/user-trip-history/internal/dto"
	port "dift_userinfo_go/user-trip-history/internal/interface/kafka"
)

type TripHistoryConsumer struct {
	service port.TripHistoryConsumerPort
}

func NewTripHistoryConsumer(
	service port.TripHistoryConsumerPort,
) *TripHistoryConsumer {
	return &TripHistoryConsumer{service: service}
}

func (c *TripHistoryConsumer) HandleMessage(
	ctx context.Context,
	payload []byte,
) error {
	trip, err := dto.TripHistoryFromPayload(payload)
	if err != nil {
		return err
	}
	return c.service.HandleTripEvent(ctx, trip)
}
