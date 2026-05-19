package repository

import (
	"context"

	"parking_booking/internal/pkg/auth"
	"parking_booking/internal/pkg/models"

	"github.com/pressly/goose/v3"
)

func (s *PostgresStore) Migrate(ctx context.Context) error {
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	return goose.Up(s.db, "migrations")
}

func (s *PostgresStore) Seed(ctx context.Context) error {
	var userCount, lotCount, spotCount int
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM users").Scan(&userCount); err != nil {
		return err
	}
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM parking_lots").Scan(&lotCount); err != nil {
		return err
	}
	if err := s.db.QueryRowContext(ctx, "SELECT count(*) FROM parking_spots").Scan(&spotCount); err != nil {
		return err
	}

	if userCount == 0 {
		adminHash, err := auth.HashPassword("admin123")
		if err != nil {
			return err
		}
		operatorHash, err := auth.HashPassword("operator123")
		if err != nil {
			return err
		}
		driverHash, err := auth.HashPassword("driver123")
		if err != nil {
			return err
		}

		if _, err := s.CreateUser(ctx, "admin", adminHash, models.RoleAdmin); err != nil {
			return err
		}
		if _, err := s.CreateUser(ctx, "operator", operatorHash, models.RoleOperator); err != nil {
			return err
		}
		if _, err := s.CreateUser(ctx, "driver", driverHash, models.RoleDriver); err != nil {
			return err
		}
	}

	if lotCount == 0 {
		seedLots := []models.ParkingLot{
			{Name: "Central Plaza", Address: "10 Main St", City: "Metroville", Capacity: 120},
			{Name: "North Garage", Address: "58 North Ave", City: "Metroville", Capacity: 80},
			{Name: "Airport Long Stay", Address: "1 Skyway", City: "Metroville", Capacity: 300},
		}
		for i := range seedLots {
			lot, err := s.CreateLot(ctx, seedLots[i])
			if err != nil {
				return err
			}
			seedLots[i].ID = lot.ID
		}
		lotCount = len(seedLots)
	}

	if spotCount == 0 {
		rows, err := s.db.QueryContext(ctx, "SELECT id FROM parking_lots ORDER BY id")
		if err != nil {
			return err
		}
		defer rows.Close()

		var lotIDs []int64
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				return err
			}
			lotIDs = append(lotIDs, id)
		}
		if err := rows.Err(); err != nil {
			return err
		}

		labels := [][]string{
			{"A-001", "A-002", "A-003"},
			{"B-001", "B-002"},
			{"C-001", "C-002", "C-003", "C-004"},
		}

		for i, lotID := range lotIDs {
			group := labels[i%len(labels)]
			for _, label := range group {
				_, err := s.CreateSpot(ctx, models.ParkingSpot{
					LotID:  lotID,
					Label:  label,
					Status: models.SpotStatusAvailable,
					Level:  "L1",
				})
				if err != nil {
					return err
				}
			}
		}
	}

	return nil
}
