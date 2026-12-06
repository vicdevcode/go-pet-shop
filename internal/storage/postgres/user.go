package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"
)

func (s *Storage) GetAllUsers(ctx context.Context) ([]models.User, error) {
	const fn = "storage.postgres.user.GetAllUsers"

	rows, err := s.db.Query(ctx, `SELECT id, name, email FROM users ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	defer rows.Close()

	var users []models.User
	for rows.Next() {
		var p models.User
		if err := rows.Scan(&p.ID, &p.Name, &p.Email); err != nil {
			return nil, fmt.Errorf("%s: %w", fn, err)
		}
		users = append(users, p)
	}

	// Проверяем ошибки итерации
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}

	return users, nil
}

func (s *Storage) GetUserByEmail(ctx context.Context, email string) (models.User, error) {
	const fn = "storage.postgres.user.GetUserByEmail"

	row := s.db.QueryRow(ctx, "SELECT id, name, email FROM users WHERE email = $1", email)

	var user models.User

	if err := row.Scan(&user.ID, &user.Name, &user.Email); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.User{}, fmt.Errorf("%s: %w", fn, storage.ErrNotFound)
		}
		return models.User{}, fmt.Errorf("%s: %w", fn, err)
	}

	return user, nil
}

func (s *Storage) CreateUser(ctx context.Context, u models.User) error {
	const fn = "storage.postgres.user.CreateUser"

	_, err := s.db.Exec(ctx,
		`INSERT INTO users (name, email) VALUES ($1, $2)`,
		u.Name, u.Email)
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
	}

	return nil
}
