package workflows

import (
    "fmt"
    "time"
    "temporal-poc/models"

    "go.temporal.io/sdk/temporal"
    "go.temporal.io/sdk/workflow"
)

// OrderProcessingWorkflow handles the complete order processing lifecycle
func OrderProcessingWorkflow(ctx workflow.Context, input models.OrderProcessingInput) error {
    logger := workflow.GetLogger(ctx)
    logger.Info("Starting order processing workflow", "orderID", input.OrderID)

    // Configure activity options
    activityOptions := workflow.ActivityOptions{
        StartToCloseTimeout: 30 * time.Second,
        RetryPolicy: &temporal.RetryPolicy{
            InitialInterval:    time.Second,
            BackoffCoefficient: 2.0,
            MaximumInterval:    30 * time.Second,
            MaximumAttempts:    3,
        },
    }
    ctx = workflow.WithActivityOptions(ctx, activityOptions)

    // Step 1: Validate and reserve inventory
    logger.Info("Validating inventory", "productID", input.ProductID, "quantity", input.Quantity)
    err := workflow.ExecuteActivity(ctx, "ValidateAndReserveInventory", models.InventoryUpdateInput{
        ProductID: input.ProductID,
        Quantity:  input.Quantity,
    }).Get(ctx, nil)
    
    if err != nil {
        logger.Error("Failed to reserve inventory", "error", err)
        return fmt.Errorf("inventory validation failed: %w", err)
    }

    // Step 2: Create order record
    logger.Info("Creating order record")
    err = workflow.ExecuteActivity(ctx, "CreateOrderRecord", input).Get(ctx, nil)
    if err != nil {
        logger.Error("Failed to create order record", "error", err)
        // Compensate: restore inventory
        compensateErr := workflow.ExecuteActivity(ctx, "RestoreInventory", models.InventoryUpdateInput{
            ProductID: input.ProductID,
            Quantity:  input.Quantity,
        }).Get(ctx, nil)
        if compensateErr != nil {
            logger.Error("Failed to compensate inventory", "error", compensateErr)
        }
        return fmt.Errorf("order creation failed: %w", err)
    }

    // Step 3: Process payment
    logger.Info("Processing payment")
    paymentInput := models.PaymentProcessingInput{
        OrderID:   input.OrderID,
        PaymentID: fmt.Sprintf("PAY-%s", input.OrderID),
        Amount:    input.Amount,
        Provider:  "stripe", // Default provider
    }
    
    err = workflow.ExecuteActivity(ctx, "ProcessPayment", paymentInput).Get(ctx, nil)
    if err != nil {
        logger.Error("Payment processing failed", "error", err)
        
        // Compensate: cancel order and restore inventory
        cancelErr := workflow.ExecuteActivity(ctx, "UpdateOrderStatus", input.OrderID, "cancelled").Get(ctx, nil)
        if cancelErr != nil {
            logger.Error("Failed to cancel order", "error", cancelErr)
        }
        
        compensateErr := workflow.ExecuteActivity(ctx, "RestoreInventory", models.InventoryUpdateInput{
            ProductID: input.ProductID,
            Quantity:  input.Quantity,
        }).Get(ctx, nil)
        if compensateErr != nil {
            logger.Error("Failed to compensate inventory", "error", compensateErr)
        }
        
        return fmt.Errorf("payment processing failed: %w", err)
    }

    // Step 4: Update order status to confirmed
    logger.Info("Confirming order")
    err = workflow.ExecuteActivity(ctx, "UpdateOrderStatus", input.OrderID, "confirmed").Get(ctx, nil)
    if err != nil {
        logger.Error("Failed to confirm order", "error", err)
        return fmt.Errorf("order confirmation failed: %w", err)
    }

    // Step 5: Schedule shipment (simulate with delay)
    logger.Info("Scheduling shipment")
    err = workflow.ExecuteActivity(ctx, "ScheduleShipment", input.OrderID).Get(ctx, nil)
    if err != nil {
        logger.Error("Failed to schedule shipment", "error", err)
        // Don't fail the entire workflow for shipment scheduling
        logger.Info("Order processed successfully despite shipment scheduling issue")
    } else {
        // Step 6: Wait for shipment processing (simulate)
        logger.Info("Waiting for shipment processing")
        err = workflow.Sleep(ctx, 10*time.Second) // Simulate shipment processing time
        if err != nil {
            return err
        }

        // Step 7: Update order to shipped
        err = workflow.ExecuteActivity(ctx, "UpdateOrderStatus", input.OrderID, "shipped").Get(ctx, nil)
        if err != nil {
            logger.Error("Failed to update order to shipped", "error", err)
        }
    }

    logger.Info("Order processing workflow completed successfully", "orderID", input.OrderID)
    return nil
}

// PaymentRetryWorkflow handles payment retries with exponential backoff
func PaymentRetryWorkflow(ctx workflow.Context, paymentInput models.PaymentProcessingInput, maxRetries int) error {
    logger := workflow.GetLogger(ctx)
    logger.Info("Starting payment retry workflow", "paymentID", paymentInput.PaymentID)

    retryPolicy := &temporal.RetryPolicy{
        InitialInterval:    5 * time.Second,
        BackoffCoefficient: 2.0,
        MaximumInterval:    2 * time.Minute,
        MaximumAttempts:    int32(maxRetries),
    }

    activityOptions := workflow.ActivityOptions{
        StartToCloseTimeout: 30 * time.Second,
        RetryPolicy:        retryPolicy,
    }
    ctx = workflow.WithActivityOptions(ctx, activityOptions)

    err := workflow.ExecuteActivity(ctx, "ProcessPayment", paymentInput).Get(ctx, nil)
    if err != nil {
        logger.Error("Payment retry workflow failed after all attempts", "error", err)
        return err
    }

    logger.Info("Payment retry workflow completed successfully")
    return nil
}