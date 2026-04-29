package reward

import (
	"context"
	"time"

	"google.golang.org/protobuf/proto"

	eventpublisher "dift_userinfo_go/user-trip-history/internal/interface/event_publisher"
	rewardport "dift_userinfo_go/user-trip-history/internal/interface/reward"
	"dift_userinfo_go/user-trip-history/internal/model"
	pb "dift_userinfo_go/user-trip-history/proto/pb/trip_reward" // <-- generated proto
)

type producerAdapter struct {
	publisher eventpublisher.Publisher
	subject   string
}

// compile-time check
var _ rewardport.RewardProducerPort = (*producerAdapter)(nil)

func NewRewardProducer(
	publisher eventpublisher.Publisher,
	subject string,
) rewardport.RewardProducerPort {
	return &producerAdapter{
		publisher: publisher,
		subject:   subject,
	}
}

func (p *producerAdapter) SendTripCompleted(
	ctx context.Context,
	trip model.TripHistory,
) error {

	// กัน block
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// =========================
	// Domain → Protobuf
	// =========================
	event := &pb.TripCompletedEvent{
		TripId: trip.TripID,
		UserId: trip.UserID,
		Fare:   trip.Fare,
	}

	// =========================
	// Marshal Protobuf
	// =========================
	payload, err := proto.Marshal(event)
	if err != nil {
		return err
	}

	return p.publisher.Publish(ctx, p.subject, []byte(trip.TripID), payload)
}
