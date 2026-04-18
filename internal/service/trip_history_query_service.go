package service

import (
	"context"

	httpport "dift_userinfo_go/user-trip-history/internal/interface/http"
	repo "dift_userinfo_go/user-trip-history/internal/interface/repository"
	serviceport "dift_userinfo_go/user-trip-history/internal/interface/service/trip"
	"dift_userinfo_go/user-trip-history/internal/model"
)

type tripHistoryQueryService struct {
	repo repo.TripHistoryRepository
}

// compile-time check
var _ httpport.TripHistoryQueryPort = (*tripHistoryQueryService)(nil)
var _ serviceport.QueryService = (*tripHistoryQueryService)(nil)

func NewTripHistoryQueryService(
	repo repo.TripHistoryRepository,
) httpport.TripHistoryQueryPort {
	return &tripHistoryQueryService{
		repo: repo,
	}
}

func (s *tripHistoryQueryService) GetUserTrips(
	ctx context.Context,
	userID string,
	limit int32,
	offset int32,
) ([]model.TripHistory, error) {
	return s.repo.GetUserTrips(ctx, userID, limit, offset)
}
