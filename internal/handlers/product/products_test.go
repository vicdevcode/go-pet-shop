package product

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
// Get All Products
// =======================

func TestGetAllProducts_Success(t *testing.T) {
	// Мокаем storage — он вернёт один продукт.
	mock := &ProductsMock{
		GetAllProductsFunc: func(ctx context.Context) ([]models.Product, error) {
			return []models.Product{
				{ID: 1, Name: "Dog Food"},
			}, nil
		},
	}

	// Создаем HTTP-запрос GET /products
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод GetAllProducts, который является http.HandlerFunc
	handler.GetAllProducts(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestGetAllProducts_Error(t *testing.T) {
	// Мокаем storage — он будет возвращать ошибку
	mock := &ProductsMock{
		GetAllProductsFunc: func(ctx context.Context) ([]models.Product, error) {
			return nil, errors.New("DB error")
		},
	}

	// Создаем запрос
	req := httptest.NewRequest(http.MethodGet, "/products", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.GetAllProducts(w, req)

	// Ожидаем HTTP 500
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

// =======================
// Get Product By ID
// =======================

func TestGetProductByID_Success(t *testing.T) {
	mock := &ProductsMock{
		GetProductByIDFunc: func(ctx context.Context, id int) (models.Product, error) {
			return models.Product{ID: 1, Name: "Product", Price: 89.99, Stock: 122}, nil
		},
	}

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Get("/products/{id}", handler.GetProductByID)

	req := httptest.NewRequest(http.MethodGet, "/products/1", nil)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestGetProductByID_Error(t *testing.T) {
	mock := &ProductsMock{
		GetProductByIDFunc: func(ctx context.Context, id int) (models.Product, error) {
			return models.Product{}, errors.New("DB error")
		},
	}

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Get("/products/{id}", handler.GetProductByID)

	req := httptest.NewRequest(http.MethodGet, "/products/0", nil)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestGetProductByID_NotFound(t *testing.T) {
	mock := &ProductsMock{
		GetProductByIDFunc: func(ctx context.Context, id int) (models.Product, error) {
			return models.Product{}, storage.ErrNotFound
		},
	}

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Get("/products/{id}", handler.GetProductByID)

	req := httptest.NewRequest(http.MethodGet, "/products/1", nil)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// =======================
// Create Product
// =======================

func TestCreateProduct_Success(t *testing.T) {
	mock := &ProductsMock{
		CreateProductFunc: func(ctx context.Context, product models.Product) (int, error) {
			return 1, nil
		},
	}

	mockProduct := models.Product{Name: "1", Price: 40.12, Stock: 4}

	bodyJSON, _ := json.Marshal(mockProduct)

	body := bytes.NewReader(bodyJSON)

	req := httptest.NewRequest(http.MethodPost, "/products", body)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.CreateProduct(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got: %d", w.Code)
	}
}

func TestCreateProduct_BadRequest(t *testing.T) {
	mock := &ProductsMock{
		CreateProductFunc: func(ctx context.Context, product models.Product) (int, error) {
			return 1, nil
		},
	}

	type BadProduct struct {
		Name  int
		Price int
		Stock int
	}

	mockProduct := BadProduct{Name: 999, Price: 40, Stock: 8}

	bodyJSON, _ := json.Marshal(mockProduct)

	body := bytes.NewReader(bodyJSON)

	req := httptest.NewRequest(http.MethodPost, "/products", body)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.CreateProduct(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got: %d", w.Code)
	}
}

func TestCreateProduct_Fail(t *testing.T) {
	mock := &ProductsMock{
		CreateProductFunc: func(ctx context.Context, product models.Product) (int, error) {
			return 1, errors.New("something happened!")
		},
	}

	mockProduct := models.Product{Name: "1", Price: 40.12, Stock: 4}

	bodyJSON, _ := json.Marshal(mockProduct)

	body := bytes.NewReader(bodyJSON)

	req := httptest.NewRequest(http.MethodPost, "/products", body)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.CreateProduct(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got: %d", w.Code)
	}
}

// =======================
// Update Product
// =======================

func TestUpdateProduct_Success(t *testing.T) {
	mock := &ProductsMock{
		UpdateProductFunc: func(ctx context.Context, product models.Product) error {
			return nil
		},
	}

	mockProduct := models.Product{Name: "2", Price: 21.12}

	bodyJSON, _ := json.Marshal(mockProduct)

	body := bytes.NewReader(bodyJSON)

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Put("/products/{id}", handler.UpdateProduct)

	req := httptest.NewRequest(http.MethodPut, "/products/1", body)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got: %d", w.Code)
	}
}

func TestUpdateProduct_BadRequest(t *testing.T) {
	mock := &ProductsMock{
		UpdateProductFunc: func(ctx context.Context, product models.Product) error {
			return nil
		},
	}

	mockProduct := models.Product{Name: "2", Price: 21.12}

	bodyJSON, _ := json.Marshal(mockProduct)

	body := bytes.NewReader(bodyJSON)

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Put("/products/{id}", handler.UpdateProduct)

	req := httptest.NewRequest(http.MethodPut, "/products/hey", body)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got: %d", w.Code)
	}
}

func TestUpdateProduct_Fail(t *testing.T) {
	mock := &ProductsMock{
		UpdateProductFunc: func(ctx context.Context, product models.Product) error {
			return errors.New("bad happening")
		},
	}

	mockProduct := models.Product{Name: "2", Price: 21.12}

	bodyJSON, _ := json.Marshal(mockProduct)

	body := bytes.NewReader(bodyJSON)

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Put("/products/{id}", handler.UpdateProduct)

	req := httptest.NewRequest(http.MethodPut, "/products/1", body)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got: %d", w.Code)
	}
}

// =======================
// Delete Product
// =======================

func TestDeleteProduct_Success(t *testing.T) {
	mock := &ProductsMock{
		DeleteProductFunc: func(ctx context.Context, id int) error {
			return nil
		},
	}

	handler := New(slog.Default(), mock)
	router := chi.NewRouter()
	router.Delete("/products/{id}", handler.DeleteProduct)

	req := httptest.NewRequest(http.MethodDelete, "/products/1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got: %d", w.Code)
	}
}

func TestDeleteProduct_BadRequest(t *testing.T) {
	mock := &ProductsMock{
		DeleteProductFunc: func(ctx context.Context, id int) error {
			return nil
		},
	}

	handler := New(slog.Default(), mock)
	router := chi.NewRouter()
	router.Delete("/products/{id}", handler.DeleteProduct)

	req := httptest.NewRequest(http.MethodDelete, "/products/delete", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got: %d", w.Code)
	}
}

func TestDeleteProduct_Fail(t *testing.T) {
	mock := &ProductsMock{
		DeleteProductFunc: func(ctx context.Context, id int) error {
			return errors.New("something bad happened >:(")
		},
	}

	handler := New(slog.Default(), mock)
	router := chi.NewRouter()
	router.Delete("/products/{id}", handler.DeleteProduct)

	req := httptest.NewRequest(http.MethodDelete, "/products/1", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got: %d", w.Code)
	}
}

// =======================
// Get Popular Products
// =======================
func TestGetPopularProducts_Success(t *testing.T) {
	mock := &ProductsMock{
		GetPopularProductsFunc: func(ctx context.Context) ([]models.PopularProduct, error) {
			return []models.PopularProduct{
				{Product: models.Product{ID: 1, Name: "Dog Food"}, TotalSold: 5},
			}, nil
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/products/popular", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)

	handler.GetPopularProducts(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestGetPopularProducts_Error(t *testing.T) {
	mock := &ProductsMock{
		GetPopularProductsFunc: func(ctx context.Context) ([]models.PopularProduct, error) {
			return nil, errors.New("DB error")
		},
	}

	req := httptest.NewRequest(http.MethodGet, "/products/popular", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.GetPopularProducts(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}
