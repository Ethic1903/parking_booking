package service

import (
	"context"
	"errors"
	"strings"

	"parking_booking/internal/pkg/auth"
	"parking_booking/internal/pkg/models"
)

func (s *Service) ListUsers(ctx context.Context) ([]models.User, error) {
	return s.store.ListUsers(ctx)
}

func (s *Service) CreateUser(ctx context.Context, username, password, role string) (models.User, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return models.User{}, errors.New("username is required")
	}
	if len(password) < 6 {
		return models.User{}, errors.New("password must be at least 6 characters")
	}
	if err := models.ValidateRole(role); err != nil {
		return models.User{}, err
	}

	hash, err := auth.HashPassword(password)
	if err != nil {
		return models.User{}, err
	}
	return s.store.CreateUser(ctx, username, hash, models.NormalizeRole(role))
}

func (s *Service) UpdateUserRole(ctx context.Context, id int64, role string) error {
	if err := models.ValidateRole(role); err != nil {
		return err
	}
	return s.store.UpdateUserRole(ctx, id, models.NormalizeRole(role))
}

func (s *Service) DeleteUser(ctx context.Context, id int64) error {
	return s.store.DeleteUser(ctx, id)
}
