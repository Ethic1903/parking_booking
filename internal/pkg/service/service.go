package service

import (
	"context"
	"strings"

	"parking_booking/internal/pkg/auth"
	"parking_booking/internal/pkg/models"
	repospec "parking_booking/internal/pkg/repository/spec"
)

type Service struct {
	store repospec.Store
}

func NewService(store repospec.Store) *Service {
	return &Service{store: store}
}

func (s *Service) Health(ctx context.Context) error {
	return s.store.Health(ctx)
}

func (s *Service) Authenticate(ctx context.Context, username, password string) (models.User, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return models.User{}, models.ErrForbidden
	}

	user, err := s.store.GetUserByUsername(ctx, username)
	if err != nil {
		return models.User{}, err
	}
	if err := auth.VerifyPassword(user.PasswordHash, password); err != nil {
		return models.User{}, models.ErrForbidden
	}
	return user, nil
}
