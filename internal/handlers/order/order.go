package order

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/render"

	"go-pet-shop/internal/models"
	"go-pet-shop/internal/storage"
)

type Orders interface {
	CreateOrder(
		ctx context.Context,
		order models.Order,
	) (int, error) // Возвращает ID созданного заказа
	AddOrderItem(ctx context.Context, orderItem models.OrderItem) error
	GetOrderByID(ctx context.Context, id int) (models.Order, error)
	GetOrdersByUserEmail(ctx context.Context, email string) ([]models.Order, error)
	GetOrderItemsByOrderID(ctx context.Context, orderID int) ([]models.OrderItem, error)
	PlaceOrder(
		ctx context.Context,
		userEmail string,
		items []models.OrderItem,
	) (int, error)
	GetUserOrderHistory(ctx context.Context, email string) ([]models.OrderDetail, error)
}

type Handler struct {
	log     *slog.Logger
	storage Orders
}

func New(log *slog.Logger, storage Orders) *Handler {
	return &Handler{
		log:     log,
		storage: storage,
	}
}

func (h *Handler) GetUserOrderHistory(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.orders.GetUserOrderHistory"

	log := h.log.With(
		slog.String("fn", fn),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	log.Info("Get user order history", slog.String("url", r.URL.String()))

	urlFormat, _ := r.Context().Value(middleware.URLFormatCtxKey).(string)

	email := chi.URLParam(r, "email")
	if email == "" {
		log.Error("empty email")
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "User email is required",
		})
		return
	}

	email = email + urlFormat

	orderHistory, err := h.storage.GetUserOrderHistory(r.Context(), email)
	if err != nil {
		log.Error("error in getting order history")
		w.WriteHeader(http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{
			"error":   "Internal Server Error",
			"message": "Failed to get order history",
		})
		return
	}

	render.JSON(w, r, orderHistory)
}

type CheckoutBody struct {
	Email      string
	OrderItems []models.OrderItem
}

func (h *Handler) Checkout(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.orders.Checkout"

	log := h.log.With(
		slog.String("fn", fn),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	log.Info("Checkout order", slog.String("url", r.URL.String()))

	var body CheckoutBody
	if err := render.DecodeJSON(r.Body, &body); err != nil {
		log.Error("failed to decode request body", slog.Any("error", err))
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Invalid JSON payload",
		})
		return
	}

	if len(body.Email) == 0 {
		log.Error("email is empty")
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Email is required",
		})
		return
	}

	if len(body.OrderItems) == 0 {
		log.Error("order items is empty")
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Order items are required",
		})
		return
	}

	for _, item := range body.OrderItems {
		if item.Quantity <= 0 {
			log.Error("order item's quantity is 0")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, map[string]string{
				"error":   "Bad request",
				"message": "Order item's quantity should be greater than 0",
			})
			return
		}
	}

	orderID, err := h.storage.PlaceOrder(r.Context(), body.Email, body.OrderItems)
	if err != nil {
		switch {
		case errors.Is(err, storage.ErrInsufficientStock):
			log.Warn("not enough stock for checkout", slog.Any("error", err))
			w.WriteHeader(http.StatusConflict)
			render.JSON(w, r, map[string]string{
				"error":   "Conflict",
				"message": "Not enough stock for the order",
			})
		case errors.Is(err, storage.ErrNotFound):
			log.Warn("user not found for checkout", slog.String("email", body.Email))
			w.WriteHeader(http.StatusNotFound)
			render.JSON(w, r, map[string]string{
				"error":   "Not found",
				"message": "User not found",
			})
		case errors.Is(err, storage.ErrInvalidInput):
			log.Warn("invalid checkout input")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, map[string]string{
				"error":   "Bad request",
				"message": "Order items are required",
			})
		default:
			log.Error("failed to checkout", slog.Any("error", err))
			w.WriteHeader(http.StatusInternalServerError)
			render.JSON(w, r, map[string]string{
				"error":   "Internal server error",
				"message": "Failed to checkout",
			})
		}
		return
	}

	w.WriteHeader(http.StatusCreated)
	render.JSON(w, r, map[string]any{
		"status": "Order placed successfully",
		"id":     orderID,
	})
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.orders.CreateOrder"

	log := h.log.With(
		slog.String("fn", fn),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	log.Info("Creating new order", slog.String("url", r.URL.String()))

	var order models.Order
	if err := render.DecodeJSON(r.Body, &order); err != nil {
		log.Error("failed to decode request body", slog.Any("error", err))
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Invalid JSON payload",
		})
		return
	}

	if order.UserID <= 0 {
		log.Error("invalid user id", slog.Int("user_id", order.UserID))
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "User ID is required and must be positive",
		})
		return
	}

	if order.TotalPrice < 0 {
		log.Error("order total price is negative", slog.Float64("total_price", order.TotalPrice))
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Order total price cannot be negative",
		})
		return
	}

	orderID, err := h.storage.CreateOrder(r.Context(), order)
	if err != nil {
		log.Error("failed to create order", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{
			"error":   "Internal server error",
			"message": "Failed to create order",
		})
		return
	}

	log.Info(
		"Order created successfully",
		slog.Int("id", orderID),
		slog.Int("user_id", order.UserID),
		slog.String("url", r.URL.String()),
	)

	order.ID = orderID
	w.WriteHeader(http.StatusCreated)
	render.JSON(w, r, map[string]any{
		"status": "Order created successfully",
		"id":     orderID,
		"order":  order,
	})
}

func (h *Handler) AddOrderItem(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.orders.AddOrderItem"

	log := h.log.With(
		slog.String("fn", fn),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	log.Info("Adding item to order", slog.String("url", r.URL.String()))

	var orderItem models.OrderItem
	if err := render.DecodeJSON(r.Body, &orderItem); err != nil {
		log.Error("failed to decode request body", slog.Any("error", err))
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Invalid JSON payload",
		})
		return
	}

	if idStr := chi.URLParam(r, "id"); idStr != "" {
		id, err := strconv.Atoi(idStr)
		if err != nil {
			log.Error("invalid order id format", slog.Any("error", err), slog.String("id", idStr))
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, map[string]string{
				"error":   "Bad request",
				"message": "Order ID must be a number",
			})
			return
		}
		orderItem.OrderID = id
	}

	if orderItem.OrderID <= 0 {
		log.Error("invalid order id", slog.Int("order_id", orderItem.OrderID))
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Order ID is required and must be positive",
		})
		return
	}

	if orderItem.ProductID <= 0 {
		log.Error("invalid product id", slog.Int("product_id", orderItem.ProductID))
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Product ID is required and must be positive",
		})
		return
	}

	if orderItem.Quantity <= 0 {
		log.Error("invalid quantity", slog.Int("quantity", orderItem.Quantity))
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Quantity must be greater than zero",
		})
		return
	}

	if err := h.storage.AddOrderItem(r.Context(), orderItem); err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			log.Warn(
				"order or product not found",
				slog.Int("order_id", orderItem.OrderID),
				slog.Int("product_id", orderItem.ProductID),
			)
			w.WriteHeader(http.StatusNotFound)
			render.JSON(w, r, map[string]string{
				"error":   "Not found",
				"message": "Order or product does not exist",
			})
			return
		}

		log.Error("failed to add order item", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{
			"error":   "Internal server error",
			"message": "Failed to add item to order",
		})
		return
	}

	log.Info(
		"Order item added successfully",
		slog.Int("order_id", orderItem.OrderID),
		slog.Int("product_id", orderItem.ProductID),
		slog.Int("quantity", orderItem.Quantity),
		slog.String("url", r.URL.String()),
	)

	w.WriteHeader(http.StatusCreated)
	render.JSON(w, r, map[string]any{
		"status":     "Order item added successfully",
		"order_item": orderItem,
	})
}

func (h *Handler) GetOrderByID(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.orders.GetOrderByID"

	log := h.log.With(
		slog.String("fn", fn),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		log.Error("empty id")
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Order ID is required",
		})
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		log.Error("invalid id format", slog.Any("error", err), slog.String("id", idStr))
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Order ID must be a number",
		})
		return
	}

	item, err := h.storage.GetOrderByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, storage.ErrNotFound) {
			log.Warn("order not found", slog.Int("id", id))
			w.WriteHeader(http.StatusNotFound)
			render.JSON(w, r, map[string]string{
				"error":   "Not found",
				"message": "Order not found",
			})
			return
		}

		log.Error("failed to get order by id", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{
			"error":   "Internal server error",
			"message": "Failed to get order by id",
		})
		return
	}

	log.Info(
		"Got order by id",
		slog.Int("id", id),
		slog.String("url", r.URL.String()),
	)

	render.JSON(w, r, item)
}

func (h *Handler) GetOrderByUserEmail(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.orders.GetOrderByUserEmail"

	log := h.log.With(
		slog.String("fn", fn),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	urlFormat, _ := r.Context().Value(middleware.URLFormatCtxKey).(string)

	email := chi.URLParam(r, "email")
	if email == "" {
		log.Error("empty email")
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "User email is required",
		})
		return
	}

	email = email + urlFormat

	orders, err := h.storage.GetOrdersByUserEmail(r.Context(), email)
	if err != nil {
		log.Error("failed to get orders by user email", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{
			"error":   "Internal server error",
			"message": "Failed to get orders by user email",
		})
		return
	}

	log.Info(
		"Retrieved orders by user email successfully",
		slog.String("email", email),
		slog.String("url", r.URL.String()),
		slog.Int("count", len(orders)),
	)

	render.JSON(w, r, orders)
}

func (h *Handler) GetOrderItemsByOrderID(w http.ResponseWriter, r *http.Request) {
	const fn = "handlers.orders.GetOrderItemsByOrderID"

	log := h.log.With(
		slog.String("fn", fn),
		slog.String("request_id", middleware.GetReqID(r.Context())),
	)

	idStr := chi.URLParam(r, "id")
	if idStr == "" {
		log.Error("empty id")
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Order ID is required",
		})
		return
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		log.Error("invalid id format", slog.Any("error", err), slog.String("id", idStr))
		w.WriteHeader(http.StatusBadRequest)
		render.JSON(w, r, map[string]string{
			"error":   "Bad request",
			"message": "Order ID must be a number",
		})
		return
	}

	items, err := h.storage.GetOrderItemsByOrderID(r.Context(), id)
	if err != nil {
		log.Error("failed to get order items by order id", slog.Any("error", err))
		w.WriteHeader(http.StatusInternalServerError)
		render.JSON(w, r, map[string]string{
			"error":   "Internal server error",
			"message": "Failed to get order items by order id",
		})
		return
	}

	log.Info(
		"Retrieved order items by order id successfully",
		slog.Int("order_id", id),
		slog.String("url", r.URL.String()),
		slog.Int("count", len(items)),
	)

	render.JSON(w, r, items)
}
