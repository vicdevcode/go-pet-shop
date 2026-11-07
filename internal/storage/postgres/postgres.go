// Package postgres
package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"go-pet-shop/internal/models"
)

type StorageInterface interface {
	// Пользователи
	CreateUser(user models.User) error
	GetUserByEmail(email string) (models.User, error)
	GetAllUsers() ([]models.User, error)
	// Товары
	CreateProduct(product models.Product) error
	GetProductByID(id int) (models.Product, error)
	GetAllProducts() ([]models.Product, error)
	UpdateProduct(product models.Product) error
	DeleteProduct(id int) error
}

type Storage struct {
	db *pgxpool.Pool
	StorageInterface
}

func New(ctx context.Context, databaseURL string) (*Storage, error) {
	const fn = "storage.postgres.New"

	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}

	return &Storage{db: db}, nil
}

func (s *Storage) Close() error {
	s.db.Close()
	return nil
}
