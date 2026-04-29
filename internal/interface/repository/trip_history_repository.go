package repository

import (
	"context"

	"dift_userinfo_go/user-trip-history/internal/model"
)

type TripHistoryRepository interface {

	// ===== Query (UI) =====
	GetUserTrips(
		ctx context.Context,
		userID string,
		limit int32,
		offset int32,
	) ([]model.TripHistory, error)
	CountByUserID(ctx context.Context, userID string) (int64, error)

	// ===== Command (Kafka / Event) =====
	UpsertTrip(
		ctx context.Context,
		trip model.TripHistory,
	) error

	// ===== Idempotency Guard =====
	WasTripCompleted(
		ctx context.Context,
		tripID string,
	) (bool, error)
}
