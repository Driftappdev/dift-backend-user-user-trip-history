package event_consumer

import "context"

type TripEventConsumer interface {
	Handle(ctx context.Context, payload []byte) error
}
