package model

import "time"

type TripHistory struct {
	TripID   string
	UserID   string
	DriverID string

	OriginLat      float64
	OriginLng      float64
	DestinationLat float64
	DestinationLng float64

	Fare   float64
	Status string

	StartTime time.Time
	EndTime   *time.Time

	CreatedAt time.Time
	UpdatedAt time.Time
}
