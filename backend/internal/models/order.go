package models

import "time"

// OrderItem is a single line item in an order.
type OrderItem struct {
	ProductID   string  `json:"product_id"`
	ProductName string  `json:"product_name"`
	Price       float64 `json:"price"`
	Quantity    int     `json:"quantity"`
}

// Order represents a customer order.
type Order struct {
	ID           string      `json:"id"`
	CustomerName string      `json:"customer_name"`
	Phone        string      `json:"phone"`
	Address      string      `json:"address"`
	Comment      string      `json:"comment"`
	Delivery     string      `json:"delivery"` // "pickup" | "courier"
	Items        []OrderItem `json:"items"`
	Total        float64     `json:"total"`
	CreatedAt    time.Time   `json:"created_at"`
}

// CreateOrderRequest is the request body for POST /api/orders.
type CreateOrderRequest struct {
	CustomerName string      `json:"customer_name"`
	Phone        string      `json:"phone"`
	Address      string      `json:"address"`
	Comment      string      `json:"comment"`
	Delivery     string      `json:"delivery"`
	Items        []OrderItem `json:"items"`
}
