package http

import (
	"context"

	"dift_userinfo_go/user-trip-history/internal/model"
)

type TripHistoryQueryPort interface {
	GetUserTrips(
		ctx context.Context,
		userID string,
		limit int32,
		offset int32,
	) ([]model.TripHistory, error)
}
