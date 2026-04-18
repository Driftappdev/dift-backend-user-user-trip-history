package trip

import (
	"context"

	"dift_userinfo_go/user-trip-history/internal/model"
)

type CommandService interface {
	HandleTripEvent(ctx context.Context, trip model.TripHistory) error
}
