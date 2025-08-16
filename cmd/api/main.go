package main

import (
    "log"
    "net/http"
    "os"
    "temporal-poc/database"
    "temporal-poc/handlers"
    "temporal-poc/temporal_client"

    "github.com/gin-gonic/gin"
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

    // Initialize handlers
    orderHandler := handlers.NewOrderHandler(db, temporalClient)

    // Setup Gin router
    r := gin.Default()

    // Add CORS middleware
    r.Use(func(c *gin.Context) {
        c.Header("Access-Control-Allow-Origin", "*")
        c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
        c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
        
        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }
        
        c.Next()
    })

    // Health check endpoint
    r.GET("/health", func(c *gin.Context) {
        c.JSON(200, gin.H{"status": "healthy"})
    })

    // API routes
    api := r.Group("/api/v1")
    {
        // Order endpoints
        api.POST("/orders", orderHandler.CreateOrder)
        api.GET("/orders", orderHandler.GetAllOrders)
        api.GET("/orders/:orderID", orderHandler.GetOrder)
        api.GET("/orders/:orderID/status", orderHandler.GetOrderStatus)
        
        // Workflow endpoints
        api.GET("/workflows/:workflowID", orderHandler.GetWorkflowStatus)
        api.POST("/workflows/:workflowID/signal", orderHandler.SendWorkflowSignal)
        
        // Inventory endpoints
        api.GET("/inventory/:productID", orderHandler.GetInventory)
    }

    // Start server
    port := getEnv("PORT", "8000")
    log.Printf("Starting API server on port %s", port)
    log.Fatal(http.ListenAndServe(":"+port, r))
}

func getEnv(key, defaultValue string) string {
    if value := os.Getenv(key); value != "" {
        return value
    }
    return defaultValue
}