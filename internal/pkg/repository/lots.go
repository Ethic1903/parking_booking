package repository

import (
	"context"

	"parking_booking/internal/pkg/models"

	"github.com/Masterminds/squirrel"
)

func (s *PostgresStore) ListLots(ctx context.Context) ([]models.ParkingLot, error) {
	query, args, err := s.sb.Select("id", "name", "address", "city", "capacity", "created_at").
		From("parking_lots").
		OrderBy("id").
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var lots []models.ParkingLot
	for rows.Next() {
		var lot models.ParkingLot
		if err := rows.Scan(&lot.ID, &lot.Name, &lot.Address, &lot.City, &lot.Capacity, &lot.CreatedAt); err != nil {
			return nil, err
		}
		lots = append(lots, lot)
	}
	return lots, rows.Err()
}

func (s *PostgresStore) CreateLot(ctx context.Context, lot models.ParkingLot) (models.ParkingLot, error) {
	query, args, err := s.sb.Insert("parking_lots").
		Columns("name", "address", "city", "capacity").
		Values(lot.Name, lot.Address, lot.City, lot.Capacity).
		Suffix("RETURNING id, created_at").
		ToSql()
	if err != nil {
		return models.ParkingLot{}, err
	}

	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&lot.ID, &lot.CreatedAt); err != nil {
		return models.ParkingLot{}, err
	}
	return lot, nil
}

func (s *PostgresStore) UpdateLot(ctx context.Context, id int64, lot models.ParkingLot) error {
	query, args, err := s.sb.Update("parking_lots").
		Set("name", lot.Name).
		Set("address", lot.Address).
		Set("city", lot.City).
		Set("capacity", lot.Capacity).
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

func (s *PostgresStore) DeleteLot(ctx context.Context, id int64) error {
	query, args, err := s.sb.Delete("parking_lots").Where(squirrel.Eq{"id": id}).ToSql()
	if err != nil {
		return err
	}

	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	return rowsAffected(res)
}
