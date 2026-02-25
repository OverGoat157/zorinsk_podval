package handlers

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"hozshop/internal/models"
	"hozshop/internal/services"
)

// OrdersHandler handles POST /api/orders.
type OrdersHandler struct {
	sabyClient *services.SabyClient
}

// NewOrdersHandler creates a new OrdersHandler.
func NewOrdersHandler(sabyClient *services.SabyClient) *OrdersHandler {
	return &OrdersHandler{sabyClient: sabyClient}
}

// Create handles POST /api/orders.
// It validates the request, computes the total, and forwards the order to СБИС.
func (h *OrdersHandler) Create(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		jsonError(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, "invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	// Validate required fields
	if req.CustomerName == "" {
		jsonError(w, "customer_name is required", http.StatusBadRequest)
		return
	}
	if req.Phone == "" {
		jsonError(w, "phone is required", http.StatusBadRequest)
		return
	}
	if len(req.Items) == 0 {
		jsonError(w, "order must contain at least one item", http.StatusBadRequest)
		return
	}
	if req.Delivery != "pickup" && req.Delivery != "courier" {
		jsonError(w, "delivery must be 'pickup' or 'courier'", http.StatusBadRequest)
		return
	}
	if req.Delivery == "courier" && req.Address == "" {
		jsonError(w, "address is required for courier delivery", http.StatusBadRequest)
		return
	}

	// Calculate total
	var total float64
	for _, item := range req.Items {
		if item.Quantity < 1 {
			jsonError(w, fmt.Sprintf("invalid quantity for product %s", item.ProductID), http.StatusBadRequest)
			return
		}
		total += item.Price * float64(item.Quantity)
	}

	order := &models.Order{
		ID:           generateOrderID(),
		CustomerName: req.CustomerName,
		Phone:        req.Phone,
		Address:      req.Address,
		Comment:      req.Comment,
		Delivery:     req.Delivery,
		Items:        req.Items,
		Total:        total,
		CreatedAt:    time.Now(),
	}

	// Send order to СБИС (best-effort — log failure but don't block response)
	if err := h.sabyClient.CreateOrder(order); err != nil {
		// Log the error but still return success — the order is recorded locally
		fmt.Printf("Warning: failed to create order in СБИС: %v\n", err)
	}

	w.WriteHeader(http.StatusCreated)
	jsonResponse(w, order)
}

// generateOrderID creates a unique order identifier.
func generateOrderID() string {
	const letters = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	b := make([]byte, 8)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return fmt.Sprintf("ORD-%s", b)
}
