package handler_logic

import (
	"context"
	"errors"

	"dift_userinfo_go/user-trip-history/internal/dto"
	eventport "dift_userinfo_go/user-trip-history/internal/interface/event_consumer"
	serviceport "dift_userinfo_go/user-trip-history/internal/interface/service/trip"
)

type TripEventHandler struct {
	command serviceport.CommandService
}

var _ eventport.TripEventConsumer = (*TripEventHandler)(nil)

func NewTripEventHandler(command serviceport.CommandService) *TripEventHandler {
	return &TripEventHandler{command: command}
}

func (h *TripEventHandler) Handle(ctx context.Context, payload []byte) error {
	if len(payload) == 0 {
		return errors.New("payload is empty")
	}

	trip, err := dto.TripHistoryFromPayload(payload)
	if err != nil {
		return err
	}

	return h.command.HandleTripEvent(ctx, trip)
}
