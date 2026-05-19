package repository

import (
	"context"
	"database/sql"
	"errors"

	"parking_booking/internal/pkg/models"

	"github.com/Masterminds/squirrel"
)

func (s *PostgresStore) ListBookings(ctx context.Context, filter models.BookingFilter) ([]models.Booking, error) {
	builder := s.sb.Select(
		"id",
		"spot_id",
		"user_id",
		"vehicle_plate",
		"start_time",
		"end_time",
		"status",
		"created_at",
	).From("bookings").OrderBy("id")

	if filter.UserID != nil {
		builder = builder.Where(squirrel.Eq{"user_id": *filter.UserID})
	}
	if filter.SpotID != nil {
		builder = builder.Where(squirrel.Eq{"spot_id": *filter.SpotID})
	}
	if filter.Status != "" {
		builder = builder.Where(squirrel.Eq{"status": filter.Status})
	}

	query, args, err := builder.ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []models.Booking
	for rows.Next() {
		var booking models.Booking
		if err := rows.Scan(
			&booking.ID,
			&booking.SpotID,
			&booking.UserID,
			&booking.VehiclePlate,
			&booking.StartTime,
			&booking.EndTime,
			&booking.Status,
			&booking.CreatedAt,
		); err != nil {
			return nil, err
		}
		bookings = append(bookings, booking)
	}
	return bookings, rows.Err()
}

func (s *PostgresStore) GetBookingByID(ctx context.Context, id int64) (models.Booking, error) {
	query, args, err := s.sb.Select(
		"id",
		"spot_id",
		"user_id",
		"vehicle_plate",
		"start_time",
		"end_time",
		"status",
		"created_at",
	).From("bookings").Where(squirrel.Eq{"id": id}).ToSql()
	if err != nil {
		return models.Booking{}, err
	}

	var booking models.Booking
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&booking.ID,
		&booking.SpotID,
		&booking.UserID,
		&booking.VehiclePlate,
		&booking.StartTime,
		&booking.EndTime,
		&booking.Status,
		&booking.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Booking{}, models.ErrNotFound
		}
		return models.Booking{}, err
	}
	return booking, nil
}

func (s *PostgresStore) CreateBooking(ctx context.Context, booking models.Booking) (models.Booking, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return models.Booking{}, err
	}
	defer tx.Rollback()

	var spotStatus string
	if err := tx.QueryRowContext(ctx, "SELECT status FROM parking_spots WHERE id = $1 FOR UPDATE", booking.SpotID).Scan(&spotStatus); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Booking{}, models.ErrNotFound
		}
		return models.Booking{}, err
	}
	if spotStatus != models.SpotStatusAvailable {
		return models.Booking{}, models.ErrConflict
	}

	query, args, err := s.sb.Insert("bookings").
		Columns("spot_id", "user_id", "vehicle_plate", "start_time", "end_time", "status").
		Values(booking.SpotID, booking.UserID, booking.VehiclePlate, booking.StartTime, booking.EndTime, booking.Status).
		Suffix("RETURNING id, created_at").
		ToSql()
	if err != nil {
		return models.Booking{}, err
	}

	if err := tx.QueryRowContext(ctx, query, args...).Scan(&booking.ID, &booking.CreatedAt); err != nil {
		return models.Booking{}, err
	}

	if _, err := tx.ExecContext(ctx, "UPDATE parking_spots SET status = $1 WHERE id = $2", models.SpotStatusReserved, booking.SpotID); err != nil {
		return models.Booking{}, err
	}

	if err := tx.Commit(); err != nil {
		return models.Booking{}, err
	}
	return booking, nil
}

func (s *PostgresStore) CancelBooking(ctx context.Context, bookingID int64) error {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var spotID int64
	var status string
	if err := tx.QueryRowContext(ctx, "SELECT spot_id, status FROM bookings WHERE id = $1 FOR UPDATE", bookingID).Scan(&spotID, &status); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.ErrNotFound
		}
		return err
	}
	if status != models.BookingStatusCancelled {
		if _, err := tx.ExecContext(ctx, "UPDATE bookings SET status = $1 WHERE id = $2", models.BookingStatusCancelled, bookingID); err != nil {
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, "UPDATE parking_spots SET status = $1 WHERE id = $2", models.SpotStatusAvailable, spotID); err != nil {
		return err
	}

	return tx.Commit()
}
