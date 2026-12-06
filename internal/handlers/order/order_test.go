package order

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"
)

// =======================
// Get Orders By User Email
// =======================

func TestGetOrderByUserEmail_Success(t *testing.T) {
	mock := &OrdersMock{
		GetOrdersByUserEmailFunc: func(ctx context.Context, email string) ([]models.Order, error) {
			return []models.Order{
				{ID: 1, UserID: 1, TotalPrice: 120.50},
			}, nil
		},
	}

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Get("/users/{email}/orders", handler.GetOrderByUserEmail)

	req := httptest.NewRequest(http.MethodGet, "/users/test@gmail.com/orders", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestGetOrderByUserEmail_Error(t *testing.T) {
	mock := &OrdersMock{
		GetOrdersByUserEmailFunc: func(ctx context.Context, email string) ([]models.Order, error) {
			return nil, errors.New("DB error")
		},
	}

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Get("/users/{email}/orders", handler.GetOrderByUserEmail)

	req := httptest.NewRequest(http.MethodGet, "/users/test@gmail.com/orders", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

// =======================
// Get Order By ID
// =======================

func TestGetOrderByID_Success(t *testing.T) {
	mock := &OrdersMock{
		GetOrderByIDFunc: func(ctx context.Context, id int) (models.Order, error) {
			return models.Order{ID: 1, UserID: 1, TotalPrice: 89.99}, nil
		},
	}

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Get("/orders/{id}", handler.GetOrderByID)

	req := httptest.NewRequest(http.MethodGet, "/orders/1", nil)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestGetOrderByID_Error(t *testing.T) {
	mock := &OrdersMock{
		GetOrderByIDFunc: func(ctx context.Context, id int) (models.Order, error) {
			return models.Order{}, errors.New("DB error")
		},
	}

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Get("/orders/{id}", handler.GetOrderByID)

	req := httptest.NewRequest(http.MethodGet, "/orders/0", nil)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestGetOrderByID_NotFound(t *testing.T) {
	mock := &OrdersMock{
		GetOrderByIDFunc: func(ctx context.Context, id int) (models.Order, error) {
			return models.Order{}, storage.ErrNotFound
		},
	}

	handler := New(slog.Default(), mock)
	router := chi.NewRouter()
	router.Get("/orders/{id}", handler.GetOrderByID)

	req := httptest.NewRequest(http.MethodGet, "/orders/1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got: %d", w.Code)
	}
}

// =======================
// Create Order
// =======================

func TestCreateOrder_Success(t *testing.T) {
	mock := &OrdersMock{
		CreateOrderFunc: func(ctx context.Context, order models.Order) (int, error) {
			return 1, nil
		},
	}

	mockOrder := models.Order{UserID: 1, TotalPrice: 40.12}

	bodyJSON, _ := json.Marshal(mockOrder)

	body := bytes.NewReader(bodyJSON)

	req := httptest.NewRequest(http.MethodPost, "/orders", body)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.CreateOrder(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got: %d", w.Code)
	}
}

func TestCreateOrder_BadRequest(t *testing.T) {
	mock := &OrdersMock{
		CreateOrderFunc: func(ctx context.Context, order models.Order) (int, error) {
			return 1, nil
		},
	}

	type BadOrder struct {
		UserID     string
		TotalPrice string
	}

	mockOrder := BadOrder{UserID: "bad", TotalPrice: "bad"}

	bodyJSON, _ := json.Marshal(mockOrder)

	body := bytes.NewReader(bodyJSON)

	req := httptest.NewRequest(http.MethodPost, "/orders", body)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.CreateOrder(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got: %d", w.Code)
	}
}

func TestCreateOrder_Fail(t *testing.T) {
	mock := &OrdersMock{
		CreateOrderFunc: func(ctx context.Context, order models.Order) (int, error) {
			return 0, errors.New("something happened!")
		},
	}

	mockOrder := models.Order{UserID: 1, TotalPrice: 40.12}

	bodyJSON, _ := json.Marshal(mockOrder)

	body := bytes.NewReader(bodyJSON)

	req := httptest.NewRequest(http.MethodPost, "/orders", body)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.CreateOrder(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got: %d", w.Code)
	}
}

// =======================
// Add Order Item
// =======================

func TestAddOrderItem_Success(t *testing.T) {
	mock := &OrdersMock{
		AddOrderItemFunc: func(ctx context.Context, orderItem models.OrderItem) error {
			return nil
		},
	}

	mockItem := models.OrderItem{ProductID: 2, Quantity: 3}

	bodyJSON, _ := json.Marshal(mockItem)

	body := bytes.NewReader(bodyJSON)

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Post("/orders/{id}/items", handler.AddOrderItem)

	req := httptest.NewRequest(http.MethodPost, "/orders/1/items", body)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got: %d", w.Code)
	}
}

func TestAddOrderItem_BadRequest(t *testing.T) {
	mock := &OrdersMock{
		AddOrderItemFunc: func(ctx context.Context, orderItem models.OrderItem) error {
			return nil
		},
	}

	mockItem := models.OrderItem{ProductID: 2, Quantity: 3}

	bodyJSON, _ := json.Marshal(mockItem)

	body := bytes.NewReader(bodyJSON)

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Post("/orders/{id}/items", handler.AddOrderItem)

	req := httptest.NewRequest(http.MethodPost, "/orders/hey/items", body)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got: %d", w.Code)
	}
}

func TestAddOrderItem_Fail(t *testing.T) {
	mock := &OrdersMock{
		AddOrderItemFunc: func(ctx context.Context, orderItem models.OrderItem) error {
			return errors.New("bad happening")
		},
	}

	mockItem := models.OrderItem{ProductID: 2, Quantity: 3}

	bodyJSON, _ := json.Marshal(mockItem)

	body := bytes.NewReader(bodyJSON)

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Post("/orders/{id}/items", handler.AddOrderItem)

	req := httptest.NewRequest(http.MethodPost, "/orders/1/items", body)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got: %d", w.Code)
	}
}

func TestAddOrderItem_NotFound(t *testing.T) {
	mock := &OrdersMock{
		AddOrderItemFunc: func(ctx context.Context, orderItem models.OrderItem) error {
			return storage.ErrNotFound
		},
	}

	mockItem := models.OrderItem{ProductID: 2, Quantity: 3}

	bodyJSON, _ := json.Marshal(mockItem)

	body := bytes.NewReader(bodyJSON)

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Post("/orders/{id}/items", handler.AddOrderItem)

	req := httptest.NewRequest(http.MethodPost, "/orders/1/items", body)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got: %d", w.Code)
	}
}

// =======================
// Checkout
// =======================

func TestCheckout_Success(t *testing.T) {
	mock := &OrdersMock{
		PlaceOrderFunc: func(ctx context.Context, userEmail string, items []models.OrderItem) (int, error) {
			return 1, nil
		},
	}

	mockBody := CheckoutBody{
		Email:      "test@gmail.com",
		OrderItems: []models.OrderItem{{ProductID: 2, Quantity: 3}},
	}

	bodyJSON, _ := json.Marshal(mockBody)

	body := bytes.NewReader(bodyJSON)

	handler := New(slog.Default(), mock)
	router := chi.NewRouter()
	router.Post("/checkout", handler.Checkout)

	req := httptest.NewRequest(http.MethodPost, "/checkout", body)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", w.Code)
	}
}

func TestCheckout_BadRequest(t *testing.T) {
	mock := &OrdersMock{
		PlaceOrderFunc: func(ctx context.Context, userEmail string, items []models.OrderItem) (int, error) {
			return 0, nil
		},
	}

	mockBody := CheckoutBody{
		OrderItems: []models.OrderItem{{ProductID: 2, Quantity: 3}},
	}

	bodyJSON, _ := json.Marshal(mockBody)

	body := bytes.NewReader(bodyJSON)

	handler := New(slog.Default(), mock)
	router := chi.NewRouter()
	router.Post("/checkout", handler.Checkout)

	req := httptest.NewRequest(http.MethodPost, "/checkout", body)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", w.Code)
	}
}

func TestCheckout_Fail(t *testing.T) {
	mock := &OrdersMock{
		PlaceOrderFunc: func(ctx context.Context, userEmail string, items []models.OrderItem) (int, error) {
			return 0, errors.New("something bad happened >:(")
		},
	}

	mockBody := CheckoutBody{
		Email:      "test@gmail.com",
		OrderItems: []models.OrderItem{{ProductID: 2, Quantity: 3}},
	}

	bodyJSON, _ := json.Marshal(mockBody)

	body := bytes.NewReader(bodyJSON)

	handler := New(slog.Default(), mock)
	router := chi.NewRouter()
	router.Post("/checkout", handler.Checkout)

	req := httptest.NewRequest(http.MethodPost, "/checkout", body)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestCheckout_NotFound(t *testing.T) {
	mock := &OrdersMock{
		PlaceOrderFunc: func(ctx context.Context, userEmail string, items []models.OrderItem) (int, error) {
			return 0, storage.ErrNotFound
		},
	}

	mockBody := CheckoutBody{
		Email:      "test@gmail.com",
		OrderItems: []models.OrderItem{{ProductID: 2, Quantity: 3}},
	}

	bodyJSON, _ := json.Marshal(mockBody)

	body := bytes.NewReader(bodyJSON)

	handler := New(slog.Default(), mock)
	router := chi.NewRouter()
	router.Post("/checkout", handler.Checkout)

	req := httptest.NewRequest(http.MethodPost, "/checkout", body)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got: %d", w.Code)
	}
}

func TestCheckout_Conflict(t *testing.T) {
	mock := &OrdersMock{
		PlaceOrderFunc: func(ctx context.Context, userEmail string, items []models.OrderItem) (int, error) {
			return 0, storage.ErrInsufficientStock
		},
	}

	mockBody := CheckoutBody{
		Email:      "test@gmail.com",
		OrderItems: []models.OrderItem{{ProductID: 2, Quantity: 3}},
	}

	bodyJSON, _ := json.Marshal(mockBody)

	body := bytes.NewReader(bodyJSON)

	handler := New(slog.Default(), mock)
	router := chi.NewRouter()
	router.Post("/checkout", handler.Checkout)

	req := httptest.NewRequest(http.MethodPost, "/checkout", body)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusConflict {
		t.Fatalf("expected 409, got: %d", w.Code)
	}
}

// =======================
// Get Order Items By Order ID
// =======================

func TestGetOrderItemsByOrderID_Success(t *testing.T) {
	mock := &OrdersMock{
		GetOrderItemsByOrderIDFunc: func(ctx context.Context, orderID int) ([]models.OrderItem, error) {
			return []models.OrderItem{
				{ID: 1, OrderID: orderID, ProductID: 2, Quantity: 3},
			}, nil
		},
	}

	handler := New(slog.Default(), mock)
	router := chi.NewRouter()
	router.Get("/orders/{id}/items", handler.GetOrderItemsByOrderID)

	req := httptest.NewRequest(http.MethodGet, "/orders/1/items", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got: %d", w.Code)
	}
}

func TestGetOrderItemsByOrderID_BadRequest(t *testing.T) {
	mock := &OrdersMock{
		GetOrderItemsByOrderIDFunc: func(ctx context.Context, orderID int) ([]models.OrderItem, error) {
			return nil, nil
		},
	}

	handler := New(slog.Default(), mock)
	router := chi.NewRouter()
	router.Get("/orders/{id}/items", handler.GetOrderItemsByOrderID)

	req := httptest.NewRequest(http.MethodGet, "/orders/bad_id/items", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got: %d", w.Code)
	}
}

func TestGetOrderItemsByOrderID_Fail(t *testing.T) {
	mock := &OrdersMock{
		GetOrderItemsByOrderIDFunc: func(ctx context.Context, orderID int) ([]models.OrderItem, error) {
			return nil, errors.New("something bad happened >:(")
		},
	}

	handler := New(slog.Default(), mock)
	router := chi.NewRouter()
	router.Get("/orders/{id}/items", handler.GetOrderItemsByOrderID)

	req := httptest.NewRequest(http.MethodGet, "/orders/1/items", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got: %d", w.Code)
	}
}

// =======================
// Get User Order History
// =======================
func TestGetUserOrderHistory_Success(t *testing.T) {
	mock := &OrdersMock{
		GetUserOrderHistoryFunc: func(ctx context.Context, email string) ([]models.OrderDetail, error) {
			return []models.OrderDetail{
				{
					ID:         1,
					TotalPrice: 120.50,
					Status:     "completed",
					Items: []models.OrderItem{
						{ID: 1, OrderID: 1, ProductID: 2, Quantity: 3},
					},
				},
			}, nil
		},
	}

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Get("/users/{email}/history", handler.GetUserOrderHistory)

	req := httptest.NewRequest(http.MethodGet, "/users/test@gmail.com/history", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestGetUserOrderHistory_BadRequest(t *testing.T) {
	mock := &OrdersMock{
		GetUserOrderHistoryFunc: func(ctx context.Context, email string) ([]models.OrderDetail, error) {
			return []models.OrderDetail{}, nil
		},
	}

	handler := New(slog.Default(), mock)

	req := httptest.NewRequest(http.MethodGet, "/users//history", nil)
	w := httptest.NewRecorder()

	handler.GetUserOrderHistory(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got: %d", w.Code)
	}
}

func TestGetUserOrderHistory_Error(t *testing.T) {
	mock := &OrdersMock{
		GetUserOrderHistoryFunc: func(ctx context.Context, email string) ([]models.OrderDetail, error) {
			return nil, errors.New("DB error")
		},
	}

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Get("/users/{email}/history", handler.GetUserOrderHistory)

	req := httptest.NewRequest(http.MethodGet, "/users/test@gmail.com/history", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}
