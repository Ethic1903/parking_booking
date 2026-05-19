package service

import (
	"context"
	"errors"
	"strings"

	"parking_booking/internal/pkg/models"
)

func (s *Service) ListLots(ctx context.Context) ([]models.ParkingLot, error) {
	return s.store.ListLots(ctx)
}

func (s *Service) CreateLot(ctx context.Context, lot models.ParkingLot) (models.ParkingLot, error) {
	lot.Name = strings.TrimSpace(lot.Name)
	lot.Address = strings.TrimSpace(lot.Address)
	lot.City = strings.TrimSpace(lot.City)
	if lot.Name == "" || lot.Address == "" || lot.City == "" {
		return models.ParkingLot{}, errors.New("name, address, and city are required")
	}
	if lot.Capacity <= 0 {
		return models.ParkingLot{}, errors.New("capacity must be greater than zero")
	}
	return s.store.CreateLot(ctx, lot)
}

func (s *Service) UpdateLot(ctx context.Context, id int64, lot models.ParkingLot) error {
	lot.Name = strings.TrimSpace(lot.Name)
	lot.Address = strings.TrimSpace(lot.Address)
	lot.City = strings.TrimSpace(lot.City)
	if lot.Name == "" || lot.Address == "" || lot.City == "" {
		return errors.New("name, address, and city are required")
	}
	if lot.Capacity <= 0 {
		return errors.New("capacity must be greater than zero")
	}
	return s.store.UpdateLot(ctx, id, lot)
}

func (s *Service) DeleteLot(ctx context.Context, id int64) error {
	return s.store.DeleteLot(ctx, id)
}
