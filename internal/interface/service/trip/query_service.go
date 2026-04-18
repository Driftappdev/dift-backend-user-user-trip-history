package trip

import (
	"context"

	"dift_userinfo_go/user-trip-history/internal/model"
)

type QueryService interface {
	GetUserTrips(
		ctx context.Context,
		userID string,
		limit int32,
		offset int32,
	) ([]model.TripHistory, error)
}
