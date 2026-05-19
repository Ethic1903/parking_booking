package models

import (
	"errors"
	"strings"
	"time"
)

const (
	RoleAdmin    = "admin"
	RoleOperator = "operator"
	RoleDriver   = "driver"
)

const (
	SpotStatusAvailable    = "available"
	SpotStatusReserved     = "reserved"
	SpotStatusOccupied     = "occupied"
	SpotStatusOutOfService = "out_of_service"
)

const (
	BookingStatusActive    = "active"
	BookingStatusCancelled = "cancelled"
	BookingStatusCompleted = "completed"
)

var (
	ErrInvalidRole          = errors.New("invalid role")
	ErrInvalidSpotStatus    = errors.New("invalid spot status")
	ErrInvalidBookingStatus = errors.New("invalid booking status")
	ErrNotFound             = errors.New("not found")
	ErrConflict             = errors.New("conflict")
	ErrForbidden            = errors.New("forbidden")
)

type User struct {
	ID           int64     `json:"id"`
	Username     string    `json:"username"`
	Role         string    `json:"role"`
	CreatedAt    time.Time `json:"created_at"`
	PasswordHash string    `json:"-"`
}

type ParkingLot struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Address   string    `json:"address"`
	City      string    `json:"city"`
	Capacity  int       `json:"capacity"`
	CreatedAt time.Time `json:"created_at"`
}

type ParkingSpot struct {
	ID        int64     `json:"id"`
	LotID     int64     `json:"lot_id"`
	Label     string    `json:"label"`
	Status    string    `json:"status"`
	Level     string    `json:"level"`
	CreatedAt time.Time `json:"created_at"`
}

type Booking struct {
	ID           int64     `json:"id"`
	SpotID       int64     `json:"spot_id"`
	UserID       int64     `json:"user_id"`
	VehiclePlate string    `json:"vehicle_plate"`
	StartTime    time.Time `json:"start_time"`
	EndTime      time.Time `json:"end_time"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
}

type BookingFilter struct {
	UserID *int64
	SpotID *int64
	Status string
}

func NormalizeRole(role string) string {
	return strings.ToLower(strings.TrimSpace(role))
}

func ValidateRole(role string) error {
	r := NormalizeRole(role)
	switch r {
	case RoleAdmin, RoleOperator, RoleDriver:
		return nil
	default:
		return ErrInvalidRole
	}
}

func NormalizeSpotStatus(status string) string {
	return strings.ToLower(strings.TrimSpace(status))
}

func ValidateSpotStatus(status string) error {
	s := NormalizeSpotStatus(status)
	switch s {
	case SpotStatusAvailable, SpotStatusReserved, SpotStatusOccupied, SpotStatusOutOfService:
		return nil
	default:
		return ErrInvalidSpotStatus
	}
}

func NormalizeBookingStatus(status string) string {
	return strings.ToLower(strings.TrimSpace(status))
}

func ValidateBookingStatus(status string) error {
	s := NormalizeBookingStatus(status)
	switch s {
	case BookingStatusActive, BookingStatusCancelled, BookingStatusCompleted:
		return nil
	default:
		return ErrInvalidBookingStatus
	}
}
