package database

import (
    "database/sql"
    "fmt"
    "log"
    // "time"
    "temporal-poc/models"

    _ "github.com/lib/pq"
)

type Database struct {
    db *sql.DB
}

func NewDatabase(host, port, user, password, dbname string) (*Database, error) {
    dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        host, port, user, password, dbname)
    
    db, err := sql.Open("postgres", dsn)
    if err != nil {
        return nil, fmt.Errorf("failed to connect to database: %w", err)
    }

    if err := db.Ping(); err != nil {
        return nil, fmt.Errorf("failed to ping database: %w", err)
    }

    log.Println("Connected to PostgreSQL database")
    return &Database{db: db}, nil
}

func (d *Database) Close() error {
    return d.db.Close()
}

// Order operations
func (d *Database) CreateOrder(order *models.Order) error {
    query := `
        INSERT INTO orders (order_id, user_id, product_id, quantity, amount, status)
        VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id, created_at, updated_at`
    
    err := d.db.QueryRow(query, order.OrderID, order.UserID, order.ProductID, 
        order.Quantity, order.Amount, order.Status).Scan(
        &order.ID, &order.CreatedAt, &order.UpdatedAt)
    
    if err != nil {
        return fmt.Errorf("failed to create order: %w", err)
    }
    return nil
}

func (d *Database) GetOrder(orderID string) (*models.Order, error) {
    query := `SELECT id, order_id, user_id, product_id, quantity, amount, status, created_at, updated_at 
              FROM orders WHERE order_id = $1`
    
    order := &models.Order{}
    err := d.db.QueryRow(query, orderID).Scan(
        &order.ID, &order.OrderID, &order.UserID, &order.ProductID,
        &order.Quantity, &order.Amount, &order.Status, &order.CreatedAt, &order.UpdatedAt)
    
    if err != nil {
        return nil, fmt.Errorf("failed to get order: %w", err)
    }
    return order, nil
}

func (d *Database) UpdateOrderStatus(orderID, status string) error {
    query := `UPDATE orders SET status = $1, updated_at = CURRENT_TIMESTAMP WHERE order_id = $2`
    
    result, err := d.db.Exec(query, status, orderID)
    if err != nil {
        return fmt.Errorf("failed to update order status: %w", err)
    }
    
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to get rows affected: %w", err)
    }
    
    if rowsAffected == 0 {
        return fmt.Errorf("order not found: %s", orderID)
    }
    
    return nil
}

// Payment operations
func (d *Database) CreatePayment(payment *models.Payment) error {
    query := `
        INSERT INTO payments (order_id, payment_id, amount, status, provider)
        VALUES ($1, $2, $3, $4, $5)
        RETURNING id, created_at`
    
    err := d.db.QueryRow(query, payment.OrderID, payment.PaymentID, 
        payment.Amount, payment.Status, payment.Provider).Scan(
        &payment.ID, &payment.CreatedAt)
    
    if err != nil {
        return fmt.Errorf("failed to create payment: %w", err)
    }
    return nil
}

func (d *Database) GetPaymentByID(paymentID string) (*models.Payment, error) {
    query := `SELECT id, order_id, payment_id, amount, status, provider, created_at 
              FROM payments WHERE payment_id = $1`
    
    payment := &models.Payment{}
    err := d.db.QueryRow(query, paymentID).Scan(
        &payment.ID, &payment.OrderID, &payment.PaymentID,
        &payment.Amount, &payment.Status, &payment.Provider, &payment.CreatedAt)
    
    if err != nil {
        if err == sql.ErrNoRows {
            return nil, nil // Payment not found, but not an error
        }
        return nil, fmt.Errorf("failed to get payment: %w", err)
    }
    return payment, nil
}

func (d *Database) UpdatePaymentStatus(paymentID, status string) error {
    query := `UPDATE payments SET status = $1 WHERE payment_id = $2`
    
    result, err := d.db.Exec(query, status, paymentID)
    if err != nil {
        return fmt.Errorf("failed to update payment status: %w", err)
    }
    
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to get rows affected: %w", err)
    }
    
    if rowsAffected == 0 {
        return fmt.Errorf("payment not found: %s", paymentID)
    }
    
    return nil
}

// Inventory operations
func (d *Database) GetInventory(productID string) (*models.Inventory, error) {
    query := `SELECT id, product_id, name, quantity, price, updated_at 
              FROM inventory WHERE product_id = $1`
    
    inventory := &models.Inventory{}
    err := d.db.QueryRow(query, productID).Scan(
        &inventory.ID, &inventory.ProductID, &inventory.Name,
        &inventory.Quantity, &inventory.Price, &inventory.UpdatedAt)
    
    if err != nil {
        return nil, fmt.Errorf("failed to get inventory: %w", err)
    }
    return inventory, nil
}

func (d *Database) UpdateInventory(productID string, quantity int) error {
    query := `UPDATE inventory SET quantity = quantity - $1, updated_at = CURRENT_TIMESTAMP 
              WHERE product_id = $2 AND quantity >= $1`
    
    result, err := d.db.Exec(query, quantity, productID)
    if err != nil {
        return fmt.Errorf("failed to update inventory: %w", err)
    }
    
    rowsAffected, err := result.RowsAffected()
    if err != nil {
        return fmt.Errorf("failed to get rows affected: %w", err)
    }
    
    if rowsAffected == 0 {
        return fmt.Errorf("insufficient inventory for product: %s", productID)
    }
    
    return nil
}

func (d *Database) RestoreInventory(productID string, quantity int) error {
    query := `UPDATE inventory SET quantity = quantity + $1, updated_at = CURRENT_TIMESTAMP 
              WHERE product_id = $2`
    
    _, err := d.db.Exec(query, quantity, productID)
    if err != nil {
        return fmt.Errorf("failed to restore inventory: %w", err)
    }
    
    return nil
}

func (d *Database) GetAllOrders() ([]models.Order, error) {
    query := `SELECT id, order_id, user_id, product_id, quantity, amount, status, created_at, updated_at 
              FROM orders ORDER BY created_at DESC`
    
    rows, err := d.db.Query(query)
    if err != nil {
        return nil, fmt.Errorf("failed to get orders: %w", err)
    }
    defer rows.Close()
    
    var orders []models.Order
    for rows.Next() {
        var order models.Order
        err := rows.Scan(&order.ID, &order.OrderID, &order.UserID, &order.ProductID,
            &order.Quantity, &order.Amount, &order.Status, &order.CreatedAt, &order.UpdatedAt)
        if err != nil {
            return nil, fmt.Errorf("failed to scan order: %w", err)
        }
        orders = append(orders, order)
    }
    
    return orders, nil
}