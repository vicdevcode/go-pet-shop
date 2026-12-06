package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"
)

func (s *Storage) CreateOrder(ctx context.Context, order models.Order) (int, error) {
	const fn = "storage.postgres.order.CreateOrder"

	var id int
	err := s.db.QueryRow(ctx,
		`INSERT INTO orders (user_id, total_price) VALUES ($1, $2) RETURNING id`,
		order.UserID, order.TotalPrice).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", fn, err)
	}

	return id, nil
}

func (s *Storage) AddOrderItem(ctx context.Context, orderItem models.OrderItem) error {
	const fn = "storage.postgres.order.AddOrderItem"

	_, err := s.db.Exec(
		ctx,
		"INSERT INTO order_items (order_id, product_id, quantity) VALUES ($1, $2, $3)",
		orderItem.OrderID,
		orderItem.ProductID,
		orderItem.Quantity,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23503" { // product или order не существует
			return fmt.Errorf("%s: %w", fn, storage.ErrNotFound)
		}
		return fmt.Errorf("%s: %w", fn, err)
	}

	return nil
}

func (s *Storage) GetOrderByID(ctx context.Context, id int) (models.Order, error) {
	const fn = "storage.postgres.order.GetOrderByID"

	row := s.db.QueryRow(
		ctx,
		"SELECT id, user_id, total_price, created_at FROM orders WHERE id = $1",
		id,
	)

	var order models.Order
	if err := row.Scan(&order.ID, &order.UserID, &order.TotalPrice, &order.CreatedAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return models.Order{}, fmt.Errorf("%s: %w", fn, storage.ErrNotFound)
		}
		return models.Order{}, fmt.Errorf("%s: %w", fn, err)
	}

	return order, nil
}

func (s *Storage) GetOrdersByUserEmail(ctx context.Context, email string) ([]models.Order, error) {
	const fn = "storage.postgres.order.GetOrdersByUserEmail"

	rows, err := s.db.Query(
		ctx,
		"SELECT o.id, o.user_id, o.total_price, o.created_at FROM orders AS o JOIN users AS u ON u.id = o.user_id WHERE u.email = $1",
		email,
	)
	if err != nil {
		return []models.Order{}, err
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.TotalPrice, &o.CreatedAt); err != nil {
			return nil, fmt.Errorf("%s: %w", fn, err)
		}
		orders = append(orders, o)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}

	return orders, nil
}

func (s *Storage) GetOrderItemsByOrderID(
	ctx context.Context,
	orderID int,
) ([]models.OrderItem, error) {
	const fn = "storage.postgres.order.GetOrderItemsByOrderID"

	rows, err := s.db.Query(
		ctx,
		"SELECT id, order_id, product_id, quantity FROM order_items WHERE order_id = $1",
		orderID,
	)
	if err != nil {
		return []models.OrderItem{}, err
	}
	defer rows.Close()

	var orderItems []models.OrderItem
	for rows.Next() {
		var oi models.OrderItem
		if err := rows.Scan(&oi.ID, &oi.OrderID, &oi.ProductID, &oi.Quantity); err != nil {
			return []models.OrderItem{}, fmt.Errorf("%s: %w", fn, err)
		}
		orderItems = append(orderItems, oi)
	}

	return orderItems, nil
}

func (s *Storage) PlaceOrder(
	ctx context.Context,
	userEmail string,
	items []models.OrderItem,
) (int, error) {
	const fn = "storage.postgres.order.PlaceOrder"

	if len(items) == 0 {
		return 0, fmt.Errorf("%s: %w", fn, storage.ErrInvalidInput)
	}

	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("%s: %w", fn, err)
	}
	defer tx.Rollback(ctx)

	var total float64
	for _, orderItem := range items {
		tag, err := tx.Exec(
			ctx,
			"UPDATE products SET stock = stock - $1 WHERE id = $2 AND stock >= $1",
			orderItem.Quantity,
			orderItem.ProductID,
		)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", fn, err)
		}

		if tag.RowsAffected() == 0 {
			return 0, fmt.Errorf(
				"%s: %w",
				fn,
				storage.ErrInsufficientStock,
			)
		}

		var price float64
		row := tx.QueryRow(ctx, "SELECT price FROM products WHERE id = $1", orderItem.ProductID)
		if err := row.Scan(&price); err != nil {
			return 0, fmt.Errorf("%s: %w", fn, err)
		}
		total += price * float64(orderItem.Quantity)
	}

	var userID int
	row := tx.QueryRow(ctx, "SELECT id FROM users WHERE email = $1", userEmail)
	if err := row.Scan(&userID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("%s: %w", fn, storage.ErrNotFound)
		}
		return 0, fmt.Errorf("%s: %w", fn, err)
	}

	var orderID int
	row = tx.QueryRow(
		ctx,
		"INSERT INTO orders (user_id, total_price) VALUES ($1, $2) RETURNING id",
		userID,
		total,
	)
	if err := row.Scan(&orderID); err != nil {
		return 0, fmt.Errorf("%s: %w", fn, err)
	}

	for _, orderItem := range items {
		if _, err := tx.Exec(
			ctx,
			"INSERT INTO order_items (order_id, product_id, quantity) VALUES ($1, $2, $3)",
			orderID,
			orderItem.ProductID,
			orderItem.Quantity,
		); err != nil {
			return 0, fmt.Errorf("%s: %w", fn, err)
		}
	}

	if _, err := tx.Exec(
		ctx,
		"INSERT INTO transactions (order_id, amount, status) VALUES ($1, $2, $3)",
		orderID,
		total,
		"completed",
	); err != nil {
		return 0, fmt.Errorf("%s: %w", fn, err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("%s: %w", fn, err)
	}

	return orderID, nil
}

func (s *Storage) GetUserOrderHistory(
	ctx context.Context,
	email string,
) ([]models.OrderDetail, error) {
	const fn = "storage.postgres.order.GetUserOrderHistory"

	rows, err := s.db.Query(
		ctx,
		`SELECT o.id, o.total_price, COALESCE(t.status, ''), oi.product_id, oi.quantity, o.created_at FROM orders AS o JOIN users AS u ON u.id = o.user_id JOIN order_items AS oi ON oi.order_id = o.id LEFT JOIN transactions AS t ON t.order_id = o.id WHERE u.email = $1 ORDER BY o.id, oi.id`,
		email,
	)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	defer rows.Close()

	orderItemMap := make(map[int][]models.OrderItem)
	var orderDetails []models.OrderDetail
	for rows.Next() {
		var o models.OrderDetail
		var p models.OrderItem
		if err := rows.Scan(
			&o.ID,
			&o.TotalPrice,
			&o.Status,
			&p.ProductID,
			&p.Quantity,
			&o.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("%s: %w", fn, err)
		}

		_, ok := orderItemMap[o.ID]
		if !ok {
			orderDetails = append(orderDetails, o)
		}

		orderItemMap[o.ID] = append(orderItemMap[o.ID], p)
	}

	for i := range orderDetails {
		orderDetails[i].Items = orderItemMap[orderDetails[i].ID]
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}

	return orderDetails, nil
}
