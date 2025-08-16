package models

import (
    "time"
)

type Order struct {
    ID        int       `json:"id" db:"id"`
    OrderID   string    `json:"order_id" db:"order_id"`
    UserID    string    `json:"user_id" db:"user_id"`
    ProductID string    `json:"product_id" db:"product_id"`
    Quantity  int       `json:"quantity" db:"quantity"`
    Amount    float64   `json:"amount" db:"amount"`
    Status    string    `json:"status" db:"status"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

type Payment struct {
    ID        int       `json:"id" db:"id"`
    OrderID   string    `json:"order_id" db:"order_id"`
    PaymentID string    `json:"payment_id" db:"payment_id"`
    Amount    float64   `json:"amount" db:"amount"`
    Status    string    `json:"status" db:"status"`
    Provider  string    `json:"provider" db:"provider"`
    CreatedAt time.Time `json:"created_at" db:"created_at"`
}

type Inventory struct {
    ID        int       `json:"id" db:"id"`
    ProductID string    `json:"product_id" db:"product_id"`
    Name      string    `json:"name" db:"name"`
    Quantity  int       `json:"quantity" db:"quantity"`
    Price     float64   `json:"price" db:"price"`
    UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Request/Response DTOs
type CreateOrderRequest struct {
    UserID    string `json:"user_id" binding:"required"`
    ProductID string `json:"product_id" binding:"required"`
    Quantity  int    `json:"quantity" binding:"required,min=1"`
}

type CreateOrderResponse struct {
    OrderID string `json:"order_id"`
    Message string `json:"message"`
}

type OrderProcessingInput struct {
    OrderID   string  `json:"order_id"`
    UserID    string  `json:"user_id"`
    ProductID string  `json:"product_id"`
    Quantity  int     `json:"quantity"`
    Amount    float64 `json:"amount"`
}

type PaymentProcessingInput struct {
    OrderID   string  `json:"order_id"`
    PaymentID string  `json:"payment_id"`
    Amount    float64 `json:"amount"`
    Provider  string  `json:"provider"`
}

type InventoryUpdateInput struct {
    ProductID string `json:"product_id"`
    Quantity  int    `json:"quantity"`
}