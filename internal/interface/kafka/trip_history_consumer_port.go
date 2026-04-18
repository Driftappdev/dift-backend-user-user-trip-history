package port

import (
	"context"
	"dift_userinfo_go/user-trip-history/internal/model"
)

// TripHistoryConsumerPort
// ใช้สำหรับรับ event จาก Kafka (Order → TripHistory)
type TripHistoryConsumerPort interface {
	HandleTripEvent(
		ctx context.Context,
		trip model.TripHistory,
	) error
}
