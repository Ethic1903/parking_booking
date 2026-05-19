package spec

import (
	"context"

	"parking_booking/internal/pkg/models"
)

type Store interface {
	Health(ctx context.Context) error
	Migrate(ctx context.Context) error
	Seed(ctx context.Context) error

	GetUserByUsername(ctx context.Context, username string) (models.User, error)
	GetUserByID(ctx context.Context, id int64) (models.User, error)
	ListUsers(ctx context.Context) ([]models.User, error)
	CreateUser(ctx context.Context, username, passwordHash, role string) (models.User, error)
	UpdateUserRole(ctx context.Context, id int64, role string) error
	DeleteUser(ctx context.Context, id int64) error

	ListLots(ctx context.Context) ([]models.ParkingLot, error)
	CreateLot(ctx context.Context, lot models.ParkingLot) (models.ParkingLot, error)
	UpdateLot(ctx context.Context, id int64, lot models.ParkingLot) error
	DeleteLot(ctx context.Context, id int64) error

	ListSpots(ctx context.Context, lotID *int64) ([]models.ParkingSpot, error)
	GetSpotByID(ctx context.Context, id int64) (models.ParkingSpot, error)
	CreateSpot(ctx context.Context, spot models.ParkingSpot) (models.ParkingSpot, error)
	UpdateSpot(ctx context.Context, id int64, spot models.ParkingSpot) error
	DeleteSpot(ctx context.Context, id int64) error

	ListBookings(ctx context.Context, filter models.BookingFilter) ([]models.Booking, error)
	GetBookingByID(ctx context.Context, id int64) (models.Booking, error)
	CreateBooking(ctx context.Context, booking models.Booking) (models.Booking, error)
	CancelBooking(ctx context.Context, bookingID int64) error
}
