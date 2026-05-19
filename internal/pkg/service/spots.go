package service

import (
	"context"
	"errors"
	"strings"

	"parking_booking/internal/pkg/models"
)

func (s *Service) ListSpots(ctx context.Context, lotID *int64) ([]models.ParkingSpot, error) {
	return s.store.ListSpots(ctx, lotID)
}

func (s *Service) CreateSpot(ctx context.Context, spot models.ParkingSpot) (models.ParkingSpot, error) {
	spot.Label = strings.TrimSpace(spot.Label)
	spot.Level = strings.TrimSpace(spot.Level)
	if spot.Label == "" {
		return models.ParkingSpot{}, errors.New("label is required")
	}
	if spot.LotID <= 0 {
		return models.ParkingSpot{}, errors.New("lot_id must be positive")
	}
	if err := models.ValidateSpotStatus(spot.Status); err != nil {
		return models.ParkingSpot{}, err
	}
	spot.Status = models.NormalizeSpotStatus(spot.Status)
	return s.store.CreateSpot(ctx, spot)
}

func (s *Service) UpdateSpot(ctx context.Context, id int64, spot models.ParkingSpot) error {
	spot.Label = strings.TrimSpace(spot.Label)
	spot.Level = strings.TrimSpace(spot.Level)
	if spot.Label == "" {
		return errors.New("label is required")
	}
	if spot.LotID <= 0 {
		return errors.New("lot_id must be positive")
	}
	if err := models.ValidateSpotStatus(spot.Status); err != nil {
		return err
	}
	spot.Status = models.NormalizeSpotStatus(spot.Status)
	return s.store.UpdateSpot(ctx, id, spot)
}

func (s *Service) DeleteSpot(ctx context.Context, id int64) error {
	return s.store.DeleteSpot(ctx, id)
}
