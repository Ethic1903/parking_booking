package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"parking_booking/internal/pkg/models"
)

func (s *Service) ListBookings(ctx context.Context, filter models.BookingFilter) ([]models.Booking, error) {
	if filter.Status != "" {
		if err := models.ValidateBookingStatus(filter.Status); err != nil {
			return nil, err
		}
		filter.Status = models.NormalizeBookingStatus(filter.Status)
	}
	return s.store.ListBookings(ctx, filter)
}

func (s *Service) GetBookingByID(ctx context.Context, id int64) (models.Booking, error) {
	return s.store.GetBookingByID(ctx, id)
}

func (s *Service) CreateBooking(ctx context.Context, booking models.Booking) (models.Booking, error) {
	booking.VehiclePlate = strings.TrimSpace(booking.VehiclePlate)
	if booking.VehiclePlate == "" {
		return models.Booking{}, errors.New("vehicle_plate is required")
	}
	if booking.SpotID <= 0 {
		return models.Booking{}, errors.New("spot_id must be positive")
	}
	if booking.UserID <= 0 {
		return models.Booking{}, errors.New("user_id must be positive")
	}
	if booking.StartTime.IsZero() || booking.EndTime.IsZero() {
		return models.Booking{}, errors.New("start_time and end_time are required")
	}
	if !booking.StartTime.Before(booking.EndTime) {
		return models.Booking{}, errors.New("start_time must be before end_time")
	}
	if booking.EndTime.Before(time.Now().Add(-1 * time.Minute)) {
		return models.Booking{}, errors.New("end_time is in the past")
	}
	booking.Status = models.BookingStatusActive
	return s.store.CreateBooking(ctx, booking)
}

func (s *Service) CancelBooking(ctx context.Context, bookingID int64) error {
	return s.store.CancelBooking(ctx, bookingID)
}
