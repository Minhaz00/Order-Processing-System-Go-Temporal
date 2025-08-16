package activities

import (
    "context"
    "fmt"
    "math/rand"
    "strings"
    "temporal-poc/database"
    "temporal-poc/models"
    "time"

    "go.temporal.io/sdk/activity"
)

type Activities struct {
    db *database.Database
}

func NewActivities(db *database.Database) *Activities {
    return &Activities{db: db}
}

// ValidateAndReserveInventory validates product availability and reserves inventory
func (a *Activities) ValidateAndReserveInventory(ctx context.Context, input models.InventoryUpdateInput) error {
    logger := activity.GetLogger(ctx)
    logger.Info("Validating and reserving inventory", "productID", input.ProductID, "quantity", input.Quantity)

    // Get current inventory
    inventory, err := a.db.GetInventory(input.ProductID)
    if err != nil {
        return fmt.Errorf("failed to get inventory for product %s: %w", input.ProductID, err)
    }

    // Check if we have enough inventory
    if inventory.Quantity < input.Quantity {
        return fmt.Errorf("insufficient inventory: requested %d, available %d", input.Quantity, inventory.Quantity)
    }

    // Reserve inventory by reducing the count
    err = a.db.UpdateInventory(input.ProductID, input.Quantity)
    if err != nil {
        return fmt.Errorf("failed to reserve inventory: %w", err)
    }

    logger.Info("Successfully reserved inventory", "productID", input.ProductID, "quantity", input.Quantity)
    return nil
}

// RestoreInventory compensates inventory reservation in case of failure
func (a *Activities) RestoreInventory(ctx context.Context, input models.InventoryUpdateInput) error {
    logger := activity.GetLogger(ctx)
    logger.Info("Restoring inventory", "productID", input.ProductID, "quantity", input.Quantity)

    err := a.db.RestoreInventory(input.ProductID, input.Quantity)
    if err != nil {
        return fmt.Errorf("failed to restore inventory: %w", err)
    }

    logger.Info("Successfully restored inventory", "productID", input.ProductID, "quantity", input.Quantity)
    return nil
}

// CreateOrderRecord creates a new order record in the database
func (a *Activities) CreateOrderRecord(ctx context.Context, input models.OrderProcessingInput) error {
    logger := activity.GetLogger(ctx)
    logger.Info("Creating order record", "orderID", input.OrderID)

    order := &models.Order{
        OrderID:   input.OrderID,
        UserID:    input.UserID,
        ProductID: input.ProductID,
        Quantity:  input.Quantity,
        Amount:    input.Amount,
        Status:    "pending",
    }

    err := a.db.CreateOrder(order)
    if err != nil {
        return fmt.Errorf("failed to create order record: %w", err)
    }

    logger.Info("Successfully created order record", "orderID", input.OrderID)
    return nil
}

// ProcessPayment simulates payment processing with external provider
func (a *Activities) ProcessPayment(ctx context.Context, input models.PaymentProcessingInput) error {
    logger := activity.GetLogger(ctx)
    logger.Info("Processing payment", "paymentID", input.PaymentID, "amount", input.Amount)

    // Check if payment already exists (for retry scenarios)
    existingPayment, err := a.db.GetPaymentByID(input.PaymentID)
    if err == nil && existingPayment != nil {
        logger.Info("Payment already exists, checking status", "paymentID", input.PaymentID, "status", existingPayment.Status)
        
        if existingPayment.Status == "completed" {
            logger.Info("Payment already completed", "paymentID", input.PaymentID)
            return nil
        }
        
        if existingPayment.Status == "failed" {
            return fmt.Errorf("payment already failed for payment %s", input.PaymentID)
        }
        
        // If status is "processing", continue with the simulation
        logger.Info("Payment is in processing state, continuing simulation", "paymentID", input.PaymentID)
    } else {
        // Create new payment record only if it doesn't exist
        payment := &models.Payment{
            OrderID:   input.OrderID,
            PaymentID: input.PaymentID,
            Amount:    input.Amount,
            Status:    "processing",
            Provider:  input.Provider,
        }

        err = a.db.CreatePayment(payment)
        if err != nil {
            // Check if it's a duplicate key error
            if strings.Contains(err.Error(), "duplicate key value violates unique constraint") {
                logger.Info("Payment record already exists, continuing with simulation", "paymentID", input.PaymentID)
            } else {
                return fmt.Errorf("failed to create payment record: %w", err)
            }
        }
    }

    // Simulate payment processing time
    time.Sleep(2 * time.Second)

    // Simulate payment success/failure (90% success rate)
    rand.Seed(time.Now().UnixNano())
    if rand.Float32() < 0.1 {
        // Update payment status to failed
        updateErr := a.db.UpdatePaymentStatus(input.PaymentID, "failed")
        if updateErr != nil {
            logger.Error("Failed to update payment status to failed", "error", updateErr)
        }
        return fmt.Errorf("payment processing failed for payment %s", input.PaymentID)
    }

    // Update payment status to completed
    err = a.db.UpdatePaymentStatus(input.PaymentID, "completed")
    if err != nil {
        return fmt.Errorf("failed to update payment status: %w", err)
    }

    logger.Info("Successfully processed payment", "paymentID", input.PaymentID)
    return nil
}

// UpdateOrderStatus updates the order status
func (a *Activities) UpdateOrderStatus(ctx context.Context, orderID, status string) error {
    logger := activity.GetLogger(ctx)
    logger.Info("Updating order status", "orderID", orderID, "status", status)

    err := a.db.UpdateOrderStatus(orderID, status)
    if err != nil {
        return fmt.Errorf("failed to update order status: %w", err)
    }

    logger.Info("Successfully updated order status", "orderID", orderID, "status", status)
    return nil
}

// ScheduleShipment simulates scheduling shipment with logistics provider
func (a *Activities) ScheduleShipment(ctx context.Context, orderID string) error {
    logger := activity.GetLogger(ctx)
    logger.Info("Scheduling shipment", "orderID", orderID)

    // Simulate API call to logistics provider
    time.Sleep(1 * time.Second)

    // Simulate occasional shipment scheduling failures (5% failure rate)
    rand.Seed(time.Now().UnixNano())
    if rand.Float32() < 0.05 {
        return fmt.Errorf("failed to schedule shipment with logistics provider for order %s", orderID)
    }

    logger.Info("Successfully scheduled shipment", "orderID", orderID)
    return nil
}

// NotifyCustomer sends notification to customer (simulation)
func (a *Activities) NotifyCustomer(ctx context.Context, orderID, message string) error {
    logger := activity.GetLogger(ctx)
    logger.Info("Sending customer notification", "orderID", orderID, "message", message)

    // Simulate notification service call
    time.Sleep(500 * time.Millisecond)

    logger.Info("Successfully sent customer notification", "orderID", orderID)
    return nil
}