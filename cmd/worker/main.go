package main

import (
    "log"
    "os"
    "temporal-poc/activities"
    "temporal-poc/database"
    "temporal-poc/temporal_client"
    "temporal-poc/workflows"

    "go.temporal.io/sdk/worker"
)

func main() {
    // Get environment variables
    dbHost := getEnv("DB_HOST", "localhost")
    dbPort := getEnv("DB_PORT", "5432")
    dbUser := getEnv("DB_USER", "postgres")
    dbPassword := getEnv("DB_PASSWORD", "password")
    dbName := getEnv("DB_NAME", "orders_db")
    temporalHost := getEnv("TEMPORAL_HOST", "localhost:7233")

    // Initialize database
    db, err := database.NewDatabase(dbHost, dbPort, dbUser, dbPassword, dbName)
    if err != nil {
        log.Fatal("Failed to initialize database:", err)
    }
    defer db.Close()

    // Initialize Temporal client
    temporalClient, err := temporal_client.NewTemporalClient(temporalHost)
    if err != nil {
        log.Fatal("Failed to initialize Temporal client:", err)
    }
    defer temporalClient.Close()

    // Initialize activities
    orderActivities := activities.NewActivities(db)

    // Create worker
    w := worker.New(temporalClient, "order-processing", worker.Options{})

    // Register workflows
    w.RegisterWorkflow(workflows.OrderProcessingWorkflow)
    w.RegisterWorkflow(workflows.PaymentRetryWorkflow)

    // Register activities
    w.RegisterActivity(orderActivities.ValidateAndReserveInventory)
    w.RegisterActivity(orderActivities.RestoreInventory)
    w.RegisterActivity(orderActivities.CreateOrderRecord)
    w.RegisterActivity(orderActivities.ProcessPayment)
    w.RegisterActivity(orderActivities.UpdateOrderStatus)
    w.RegisterActivity(orderActivities.ScheduleShipment)
    w.RegisterActivity(orderActivities.NotifyCustomer)

    log.Println("Starting Temporal worker...")
    
    // Start listening to the Task Queue
    err = w.Run(worker.InterruptCh())
    if err != nil {
        log.Fatal("Unable to start worker:", err)
    }

    log.Println("Worker stopped")
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}