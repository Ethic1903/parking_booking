package repository

import (
	"context"
	"database/sql"
	"errors"

	"parking_booking/internal/pkg/models"

	"github.com/Masterminds/squirrel"
)

func (s *PostgresStore) ListSpots(ctx context.Context, lotID *int64) ([]models.ParkingSpot, error) {
	builder := s.sb.Select("id", "lot_id", "label", "status", "level", "created_at").From("parking_spots").OrderBy("id")
	if lotID != nil {
		builder = builder.Where(squirrel.Eq{"lot_id": *lotID})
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

	var spots []models.ParkingSpot
	for rows.Next() {
		var spot models.ParkingSpot
		if err := rows.Scan(&spot.ID, &spot.LotID, &spot.Label, &spot.Status, &spot.Level, &spot.CreatedAt); err != nil {
			return nil, err
		}
		spots = append(spots, spot)
	}
	return spots, rows.Err()
}

func (s *PostgresStore) GetSpotByID(ctx context.Context, id int64) (models.ParkingSpot, error) {
	query, args, err := s.sb.Select("id", "lot_id", "label", "status", "level", "created_at").
		From("parking_spots").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return models.ParkingSpot{}, err
	}

	var spot models.ParkingSpot
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&spot.ID,
		&spot.LotID,
		&spot.Label,
		&spot.Status,
		&spot.Level,
		&spot.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.ParkingSpot{}, models.ErrNotFound
		}
		return models.ParkingSpot{}, err
	}
	return spot, nil
}

func (s *PostgresStore) CreateSpot(ctx context.Context, spot models.ParkingSpot) (models.ParkingSpot, error) {
	query, args, err := s.sb.Insert("parking_spots").
		Columns("lot_id", "label", "status", "level").
		Values(spot.LotID, spot.Label, spot.Status, spot.Level).
		Suffix("RETURNING id, created_at").
		ToSql()
	if err != nil {
		return models.ParkingSpot{}, err
	}

	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&spot.ID, &spot.CreatedAt); err != nil {
		return models.ParkingSpot{}, err
	}
	return spot, nil
}

func (s *PostgresStore) UpdateSpot(ctx context.Context, id int64, spot models.ParkingSpot) error {
	query, args, err := s.sb.Update("parking_spots").
		Set("lot_id", spot.LotID).
		Set("label", spot.Label).
		Set("status", spot.Status).
		Set("level", spot.Level).
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return err
	}

	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	return rowsAffected(res)
}

func (s *PostgresStore) DeleteSpot(ctx context.Context, id int64) error {
	query, args, err := s.sb.Delete("parking_spots").Where(squirrel.Eq{"id": id}).ToSql()
	if err != nil {
		return err
	}

	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	return rowsAffected(res)
}
