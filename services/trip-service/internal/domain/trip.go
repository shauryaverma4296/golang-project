package domain

import (
	"context"
	tripTypes "ride-sharing/services/trip-service/pkg/types"
	"ride-sharing/shared/types"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TripModel struct {
	ID       primitive.ObjectID
	UserID   string
	Status   string
	RideFare *RideFareModel
}

type TripRepository interface {
	CreateTrip(ctx context.Context, trip *TripModel) (*TripModel, error) // db driver as context
	// GetTripByID(id string) (TripModel, error)
	// UpdateTrip(trip TripModel) error
	// DeleteTrip(id string) error
}

type TripService interface {
	CreateTrip(ctx context.Context, fare *RideFareModel) (*TripModel, error)
	GetRoute(ctex context.Context, pickup, destination *types.Coordinate, useOsrmApi bool) (*tripTypes.OsrmApiResponse, error)
	// GetTripByID(ctx context.Context, id string) (TripModel, error)
	// UpdateTrip(ctx context.Context, trip TripModel) error
	// DeleteTrip(ctx context.Context, id string) error
}
