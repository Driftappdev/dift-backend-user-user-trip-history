package dto

import (
	"time"

	"dift_userinfo_go/user-trip-history/internal/model"
	pb "dift_userinfo_go/user-trip-history/proto/pb/order_trip_history"

	"google.golang.org/protobuf/proto"
)

// TripHistoryFromPayload แปลง payload -> model
func TripHistoryFromPayload(payload []byte) (model.TripHistory, error) {
	var event pb.TripEvent
	if err := proto.Unmarshal(payload, &event); err != nil {
		return model.TripHistory{}, err
	}
	return TripHistoryFromPB(&event), nil
}

// TripHistoryFromPB แปลง pb -> model (Enterprise-safe version)
func TripHistoryFromPB(e *pb.TripEvent) model.TripHistory {

	// =========================
	// Convert start_time
	// =========================
	startTime := time.Unix(e.StartTime, 0).UTC()

	// =========================
	// Convert end_time (nullable)
	// =========================
	var endTime *time.Time
	if e.EndTime > 0 {
		t := time.Unix(e.EndTime, 0).UTC()
		endTime = &t
	}

	return model.TripHistory{
		TripID:         e.TripId,
		UserID:         e.UserId,
		DriverID:       e.DriverId,
		OriginLat:      e.OriginLat,
		OriginLng:      e.OriginLng,
		DestinationLat: e.DestinationLat,
		DestinationLng: e.DestinationLng,
		Fare:           e.Fare,
		Status:         e.Status,
		StartTime:      startTime,
		EndTime:        endTime,
	}
}
