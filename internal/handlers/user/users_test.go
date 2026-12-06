package user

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
// Get All Users
// =======================

func TestGetAllUsers_Success(t *testing.T) {
	// Мокаем storage — он вернёт один продукт.
	mock := &UsersMock{
		GetAllUsersFunc: func(ctx context.Context) ([]models.User, error) {
			return []models.User{
				{ID: 1, Name: "Viktor", Email: "iv.ivt202@gmail.com"},
				{ID: 2, Name: "Ivan", Email: "test@gmail.com"},
			}, nil
		},
	}

	// Создаем HTTP-запрос GET /users
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	// Создаем хендлер с мок-хранилищем
	handler := New(slog.Default(), mock)

	// Вызываем метод GetAllUsers, который является http.HandlerFunc
	handler.GetAllUsers(w, req)

	// Проверяем HTTP-код
	if w.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", w.Code)
	}
}

func TestGetAllUsers_Error(t *testing.T) {
	// Мокаем storage — он будет возвращать ошибку
	mock := &UsersMock{
		GetAllUsersFunc: func(ctx context.Context) ([]models.User, error) {
			return nil, errors.New("DB error")
		},
	}

	// Создаем запрос
	req := httptest.NewRequest(http.MethodGet, "/users", nil)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.GetAllUsers(w, req)

	// Ожидаем HTTP 500
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

// =======================
// Get User By Email
// =======================

func TestGetUserByID_Success(t *testing.T) {
	mock := &UsersMock{
		GetUserByEmailFunc: func(ctx context.Context, email string) (models.User, error) {
			return models.User{ID: 1, Name: "Viktor", Email: "iv.ivt202@gmail.com"}, nil
		},
	}

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Get("/users/{email}", handler.GetUserByEmail)

	req := httptest.NewRequest(http.MethodGet, "/users/iv.ivt202@gmail.com", nil)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}

func TestGetUserByID_Error(t *testing.T) {
	mock := &UsersMock{
		GetUserByEmailFunc: func(ctx context.Context, email string) (models.User, error) {
			return models.User{}, errors.New("DB error")
		},
	}

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Get("/user/{email}", handler.GetUserByEmail)

	req := httptest.NewRequest(http.MethodGet, "/user/lol", nil)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w.Code)
	}
}

func TestGetUserByID_NotFound(t *testing.T) {
	mock := &UsersMock{
		GetUserByEmailFunc: func(ctx context.Context, email string) (models.User, error) {
			return models.User{}, storage.ErrNotFound
		},
	}

	handler := New(slog.Default(), mock)

	router := chi.NewRouter()
	router.Get("/users/{email}", handler.GetUserByEmail)

	req := httptest.NewRequest(http.MethodGet, "/users/nobody@gmail.com", nil)

	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", w.Code)
	}
}

// =======================
// Create User
// =======================

func TestCreateUser_Success(t *testing.T) {
	mock := &UsersMock{
		CreateUserFunc: func(ctx context.Context, user models.User) error {
			return nil
		},
	}

	mockUser := models.User{Name: "Viktor", Email: "iv.ivt202@gmail.com"}

	bodyJSON, _ := json.Marshal(mockUser)

	body := bytes.NewReader(bodyJSON)

	req := httptest.NewRequest(http.MethodPost, "/users", body)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.CreateUser(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got: %d", w.Code)
	}
}

func TestCreateUser_BadRequest(t *testing.T) {
	mock := &UsersMock{
		CreateUserFunc: func(ctx context.Context, user models.User) error {
			return nil
		},
	}

	type BadUser struct {
		Name  int
		Email int
	}

	mockUser := BadUser{Name: 999, Email: 0}

	bodyJSON, _ := json.Marshal(mockUser)

	body := bytes.NewReader(bodyJSON)

	req := httptest.NewRequest(http.MethodPost, "/users", body)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.CreateUser(w, req)

	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got: %d", w.Code)
	}
}

func TestCreateUser_Fail(t *testing.T) {
	mock := &UsersMock{
		CreateUserFunc: func(ctx context.Context, user models.User) error {
			return errors.New("something happened!")
		},
	}

	mockUser := models.User{Name: "Viktor", Email: "iv.ivt202@gmail.com"}

	bodyJSON, _ := json.Marshal(mockUser)

	body := bytes.NewReader(bodyJSON)

	req := httptest.NewRequest(http.MethodPost, "/users", body)
	w := httptest.NewRecorder()

	handler := New(slog.Default(), mock)
	handler.CreateUser(w, req)

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got: %d", w.Code)
	}
}
