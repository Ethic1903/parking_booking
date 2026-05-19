package repository

import (
	"context"
	"database/sql"
	"errors"

	"parking_booking/internal/pkg/models"

	"github.com/Masterminds/squirrel"
)

func (s *PostgresStore) GetUserByUsername(ctx context.Context, username string) (models.User, error) {
	query, args, err := s.sb.Select("id", "username", "password_hash", "role", "created_at").
		From("users").
		Where(squirrel.Eq{"username": username}).
		ToSql()
	if err != nil {
		return models.User{}, err
	}

	var user models.User
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, models.ErrNotFound
		}
		return models.User{}, err
	}
	return user, nil
}

func (s *PostgresStore) GetUserByID(ctx context.Context, id int64) (models.User, error) {
	query, args, err := s.sb.Select("id", "username", "password_hash", "role", "created_at").
		From("users").
		Where(squirrel.Eq{"id": id}).
		ToSql()
	if err != nil {
		return models.User{}, err
	}

	var user models.User
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.User{}, models.ErrNotFound
		}
		return models.User{}, err
	}
	return user, nil
}

func (s *PostgresStore) ListUsers(ctx context.Context) ([]models.User, error) {
	query, args, err := s.sb.Select("id", "username", "role", "created_at").
		From("users").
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

	var users []models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Username, &user.Role, &user.CreatedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	return users, rows.Err()
}

func (s *PostgresStore) CreateUser(ctx context.Context, username, passwordHash, role string) (models.User, error) {
	query, args, err := s.sb.Insert("users").
		Columns("username", "password_hash", "role").
		Values(username, passwordHash, role).
		Suffix("RETURNING id, created_at").
		ToSql()
	if err != nil {
		return models.User{}, err
	}

	var user models.User
	user.Username = username
	user.Role = role
	if err := s.db.QueryRowContext(ctx, query, args...).Scan(&user.ID, &user.CreatedAt); err != nil {
		if isUniqueViolation(err) {
			return models.User{}, models.ErrConflict
		}
		return models.User{}, err
	}
	return user, nil
}

func (s *PostgresStore) UpdateUserRole(ctx context.Context, id int64, role string) error {
	query, args, err := s.sb.Update("users").
		Set("role", role).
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

func (s *PostgresStore) DeleteUser(ctx context.Context, id int64) error {
	query, args, err := s.sb.Delete("users").Where(squirrel.Eq{"id": id}).ToSql()
	if err != nil {
		return err
	}

	res, err := s.db.ExecContext(ctx, query, args...)
	if err != nil {
		return err
	}
	return rowsAffected(res)
}
