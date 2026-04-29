package dto

import (
	pb "dift_userinfo_go/user-trip-history/proto/pb/trip_reward"

	"google.golang.org/protobuf/proto"
)

type TripHistoryDTO struct {
	TripID    string
	UserID    string
	DriverID  string
	Fare      float64
	Status    string
	StartTime int64
	EndTime   int64
}

// TripToRewardEvent แปลง model -> protobuf bytes
func TripToRewardEvent(trip TripHistoryDTO) ([]byte, error) {
	event := &pb.TripCompletedEvent{
		TripId:    trip.TripID,
		UserId:    trip.UserID,
		DriverId:  trip.DriverID,
		Fare:      trip.Fare,
		Status:    trip.Status,
		StartTime: trip.StartTime,
		EndTime:   trip.EndTime,
	}
	return proto.Marshal(event)
}
