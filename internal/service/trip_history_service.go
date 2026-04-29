package service

import (
	"context"
	"strings"
	"time"

	repo "dift_userinfo_go/user-trip-history/internal/interface/repository"
	reward "dift_userinfo_go/user-trip-history/internal/interface/reward"
	serviceport "dift_userinfo_go/user-trip-history/internal/interface/service/trip"
	"dift_userinfo_go/user-trip-history/internal/model"
)

type TripHistoryCommandService struct {
	repo   repo.TripHistoryRepository
	reward reward.RewardProducerPort
}

var _ serviceport.CommandService = (*TripHistoryCommandService)(nil)

func NewTripHistoryCommandService(
	repo repo.TripHistoryRepository,
	reward reward.RewardProducerPort,
) *TripHistoryCommandService {
	return &TripHistoryCommandService{
		repo:   repo,
		reward: reward,
	}
}

func (s *TripHistoryCommandService) HandleTripEvent(
	ctx context.Context,
	trip model.TripHistory,
) error {
	now := time.Now().UTC()
	if trip.CreatedAt.IsZero() {
		trip.CreatedAt = now
	}
	trip.UpdatedAt = now

	alreadyCompleted, err := s.repo.WasTripCompleted(ctx, trip.TripID)
	if err != nil {
		return err
	}

	if err := s.repo.UpsertTrip(ctx, trip); err != nil {
		return err
	}

	if strings.EqualFold(trip.Status, "completed") && !alreadyCompleted {
		return s.reward.SendTripCompleted(ctx, trip)
	}

	return nil
}
