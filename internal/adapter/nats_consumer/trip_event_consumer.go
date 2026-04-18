package nats_consumer

import (
	"context"

	eventport "dift_userinfo_go/user-trip-history/internal/interface/event_consumer"
)

type TripEventConsumer struct {
	handler eventport.TripEventConsumer
}

func NewTripEventConsumer(handler eventport.TripEventConsumer) *TripEventConsumer {
	return &TripEventConsumer{handler: handler}
}

func (c *TripEventConsumer) Handle(
	ctx context.Context,
	_ []byte,
	payload []byte,
) error {
	return c.handler.Handle(ctx, payload)
}
