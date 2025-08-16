# Code Structure Documentation

## Project Organization

### Directory Structure

```
temporal-poc/
├── cmd/                      # Application entry points
│   ├── api/                  # REST API service
│   │   └── main.go          # API server main
│   └── worker/              # Temporal worker service
│       └── main.go          # Worker main
├── models/                   # Data models and DTOs
│   └── models.go            # Order, Payment, Inventory models
├── database/                 # Database layer
│   └── database.go          # Database operations and queries
├── workflows/                # Temporal workflow definitions
│   └── workflows.go         # Order processing workflows
├── activities/               # Temporal activity implementations
│   └── activities.go        # Business logic activities
├── handlers/                 # HTTP request handlers
│   └── handlers.go          # REST API handlers
├── temporal_client/          # Temporal client configuration
│   └── client.go            # Temporal client setup
├── temporal/                 # Temporal server configuration
│   └── development-sql.yaml # Temporal config
├── docs/                     # Documentation
├── docker-compose.yml        # Container orchestration
├── Dockerfile.api           # API service container
├── Dockerfile.worker        # Worker service container
├── init.sql                 # Database initialization
├── go.mod                   # Go module dependencies
├── go.sum                   # Dependency checksums
├── Makefile                 # Build automation
└── README.md                # Project overview
```

## Code Architecture

### Layered Architecture

```mermaid
graph TB
    subgraph "Presentation Layer"
        HTTP[HTTP Handlers]
        REST[REST API Endpoints]
    end
    
    subgraph "Business Logic Layer"
        WF[Temporal Workflows]
        ACT[Temporal Activities]
        SVC[Business Services]
    end
    
    subgraph "Data Access Layer"
        DB[Database Operations]
        REPO[Repository Pattern]
        MODEL[Data Models]
    end
    
    subgraph "Infrastructure Layer"
        TEMPORAL[Temporal Client]
        POSTGRES[PostgreSQL]
        DOCKER[Docker Containers]
    end
    
    HTTP --> WF
    REST --> ACT
    WF --> ACT
    ACT --> DB
    DB --> MODEL
    WF --> TEMPORAL
    DB --> POSTGRES
    
    style HTTP fill:#e3f2fd
    style WF fill:#f3e5f5
    style DB fill:#e8f5e8
    style TEMPORAL fill:#fff3e0
```

## Core Components

### 1. Models Package (`models/models.go`)

#### Data Models

```go
// Core business entities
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
```

#### Request/Response DTOs

```mermaid
classDiagram
    class CreateOrderRequest {
        +string UserID
        +string ProductID
        +int Quantity
        +validate()
    }
    
    class CreateOrderResponse {
        +string OrderID
        +string Message
    }
    
    class OrderProcessingInput {
        +string OrderID
        +string UserID
        +string ProductID
        +int Quantity
        +float64 Amount
    }
    
    CreateOrderRequest --> CreateOrderResponse : transforms to
    CreateOrderRequest --> OrderProcessingInput : creates
```

### 2. Database Package (`database/database.go`)

#### Database Connection Management

```mermaid
sequenceDiagram
    participant APP as Application
    participant DB as Database
    participant PG as PostgreSQL

    APP->>DB: NewDatabase(host, port, user, password, dbname)
    DB->>PG: sql.Open("postgres", dsn)
    PG-->>DB: Connection Pool
    DB->>PG: db.Ping()
    PG-->>DB: Connection Verified
    DB-->>APP: Database Instance
```

#### Repository Pattern Implementation

```go
type Database struct {
    db *sql.DB
}

// Order operations
func (d *Database) CreateOrder(order *models.Order) error
func (d *Database) GetOrder(orderID string) (*models.Order, error)
func (d *Database) UpdateOrderStatus(orderID, status string) error

// Payment operations  
func (d *Database) CreatePayment(payment *models.Payment) error
func (d *Database) GetPaymentByID(paymentID string) (*models.Payment, error)
func (d *Database) UpdatePaymentStatus(paymentID, status string) error

// Inventory operations
func (d *Database) GetInventory(productID string) (*models.Inventory, error)
func (d *Database) UpdateInventory(productID string, quantity int) error
func (d *Database) RestoreInventory(productID string, quantity int) error
```

### 3. Workflows Package (`workflows/workflows.go`)

#### Workflow Definition Structure

```mermaid
flowchart TD
    A[OrderProcessingWorkflow] --> B[Activity Options Setup]
    B --> C[ValidateAndReserveInventory]
    C --> D[CreateOrderRecord]
    D --> E[ProcessPayment]
    E --> F[UpdateOrderStatus]
    F --> G[ScheduleShipment]
    G --> H[Sleep 10s]
    H --> I[UpdateOrderStatus: Shipped]
    
    E -->|Failure| J[Compensation Logic]
    J --> K[UpdateOrderStatus: Cancelled]
    J --> L[RestoreInventory]
    
    style A fill:#e3f2fd
    style J fill:#ffebee
```

#### Workflow Implementation Pattern

```go
func OrderProcessingWorkflow(ctx workflow.Context, input models.OrderProcessingInput) error {
    // Setup activity options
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

    // Execute activities with error handling and compensation
    if err := workflow.ExecuteActivity(ctx, "ActivityName", input).Get(ctx, nil); err != nil {
        // Compensation logic
        return err
    }
    
    return nil
}
```

### 4. Activities Package (`activities/activities.go`)

#### Activity Structure Pattern

```mermaid
classDiagram
    class Activities {
        -db *database.Database
        +NewActivities(db) Activities
        +ValidateAndReserveInventory(ctx, input) error
        +CreateOrderRecord(ctx, input) error
        +ProcessPayment(ctx, input) error
        +UpdateOrderStatus(ctx, orderID, status) error
        +ScheduleShipment(ctx, orderID) error
        +RestoreInventory(ctx, input) error
    }
    
    class ActivityPattern {
        +Input Validation
        +Business Logic
        +Database Operations
        +Error Handling
        +Logging
        +Idempotency
    }
    
    Activities --> ActivityPattern : implements
```

#### Activity Implementation Pattern

```go
func (a *Activities) ProcessPayment(ctx context.Context, input models.PaymentProcessingInput) error {
    logger := activity.GetLogger(ctx)
    logger.Info("Processing payment", "paymentID", input.PaymentID)

    // Idempotency check
    existingPayment, err := a.db.GetPaymentByID(input.PaymentID)
    if err == nil && existingPayment != nil {
        if existingPayment.Status == "completed" {
            return nil // Already processed
        }
    }

    // Business logic
    // Database operations
    // Error handling
    
    return nil
}
```

### 5. Handlers Package (`handlers/handlers.go`)

#### REST API Handler Structure

```mermaid
sequenceDiagram
    participant C as Client
    participant H as Handler
    participant DB as Database
    participant TC as Temporal Client

    C->>H: HTTP Request
    H->>H: Request Validation
    H->>DB: Query Data (if needed)
    H->>TC: Start Workflow
    TC-->>H: Workflow Started
    H->>H: Prepare Response
    H-->>C: HTTP Response
```

#### Handler Implementation Pattern

```go
type OrderHandler struct {
    db             *database.Database
    temporalClient client.Client
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
    // 1. Request binding and validation
    var req models.CreateOrderRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // 2. Business logic
    // 3. Start Temporal workflow
    // 4. Response formation
    // 5. Error handling
}
```

### 6. Main Applications

#### API Service (`cmd/api/main.go`)

```mermaid
flowchart TD
    A[main.go] --> B[Load Environment Variables]
    B --> C[Initialize Database]
    C --> D[Initialize Temporal Client]
    D --> E[Setup Gin Router]
    E --> F[Register Routes]
    F --> G[Start HTTP Server]
    
    G --> H[Health Check Endpoint]
    G --> I[Order Endpoints]
    G --> J[Workflow Endpoints]
    G --> K[Inventory Endpoints]
```

#### Worker Service (`cmd/worker/main.go`)

```mermaid
flowchart TD
    A[main.go] --> B[Load Environment Variables]
    B --> C[Initialize Database]
    C --> D[Initialize Temporal Client]
    D --> E[Create Worker Instance]
    E --> F[Register Workflows]
    F --> G[Register Activities]
    G --> H[Start Worker]
    H --> I[Listen to Task Queue]
```

## Design Patterns

### 1. Repository Pattern

```mermaid
classDiagram
    class IRepository {
        <<interface>>
        +Create(entity) error
        +GetByID(id) entity
        +Update(entity) error
        +Delete(id) error
    }
    
    class OrderRepository {
        -db *sql.DB
        +CreateOrder(order) error
        +GetOrder(orderID) Order
        +UpdateOrderStatus(orderID, status) error
    }
    
    class PaymentRepository {
        -db *sql.DB
        +CreatePayment(payment) error
        +GetPaymentByID(paymentID) Payment
        +UpdatePaymentStatus(paymentID, status) error
    }
    
    IRepository <|-- OrderRepository
    IRepository <|-- PaymentRepository
```

### 2. Factory Pattern

```go
// Client factory for different environments
func NewTemporalClient(hostPort string) (client.Client, error) {
    return client.Dial(client.Options{
        HostPort: hostPort,
    })
}

// Database factory with connection pooling
func NewDatabase(host, port, user, password, dbname string) (*Database, error) {
    dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
        host, port, user, password, dbname)
    
    db, err := sql.Open("postgres", dsn)
    // Configuration and validation
    return &Database{db: db}, nil
}
```

### 3. Dependency Injection

```mermaid
graph TD
    A[main.go] --> B[Database Instance]
    A --> C[Temporal Client]
    B --> D[Activities Instance]
    C --> D
    B --> E[Handlers Instance]
    C --> E
    D --> F[Worker Registration]
    E --> G[Router Registration]
```

### 4. Saga Pattern (Compensation)

```go
// Workflow with compensation logic
func OrderProcessingWorkflow(ctx workflow.Context, input OrderProcessingInput) error {
    // Forward activities
    if err := executeForwardActivities(ctx, input); err != nil {
        // Compensation activities
        if compErr := executeCompensationActivities(ctx, input); compErr != nil {
            // Log compensation failure
        }
        return err
    }
    return nil
}
```

## Configuration Management

### Environment Variables

```mermaid
flowchart LR
    A[Environment Variables] --> B[Database Config]
    A --> C[Temporal Config]
    A --> D[Server Config]
    
    B --> E[Connection String]
    C --> F[Host:Port]
    D --> G[Listen Port]
    
    E --> H[Database Connection]
    F --> I[Temporal Client]
    G --> J[HTTP Server]
```

### Configuration Structure

```go
type Config struct {
    Database struct {
        Host     string
        Port     string
        User     string
        Password string
        Name     string
    }
    Temporal struct {
        Host string
    }
    Server struct {
        Port string
    }
}

func loadConfig() *Config {
    return &Config{
        Database: struct{...}{
            Host:     getEnv("DB_HOST", "localhost"),
            Port:     getEnv("DB_PORT", "5432"),
            // ...
        },
        // ...
    }
}
```

## Error Handling Strategy

### Error Types

```mermaid
graph TD
    A[Application Errors] --> B[Validation Errors]
    A --> C[Business Logic Errors]
    A --> D[Infrastructure Errors]
    
    B --> E[HTTP 400 Bad Request]
    C --> F[HTTP 422 Unprocessable Entity]
    D --> G[HTTP 500 Internal Server Error]
    
    D --> H[Database Errors]
    D --> I[Network Errors]
    D --> J[Temporal Errors]
```

### Error Handling Pattern

```go
func (h *OrderHandler) CreateOrder(c *gin.Context) {
    // Input validation errors
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }
    
    // Business logic errors
    if inventory.Quantity < req.Quantity {
        c.JSON(http.StatusUnprocessableEntity, gin.H{
            "error": "insufficient inventory",
            "available": inventory.Quantity,
        })
        return
    }
    
    // Infrastructure errors
    if err := startWorkflow(); err != nil {
        log.Error("Failed to start workflow", err)
        c.JSON(http.StatusInternalServerError, gin.H{
            "error": "internal server error",
        })
        return
    }
}
```

## Testing Structure

### Test Organization

```mermaid
graph TB
    A[Testing Strategy] --> B[Unit Tests]
    A --> C[Integration Tests]
    A --> D[End-to-End Tests]
    
    B --> E[Activity Tests]
    B --> F[Handler Tests]
    B --> G[Database Tests]
    
    C --> H[Workflow Tests]
    C --> I[API Integration Tests]
    
    D --> J[Complete Flow Tests]
    D --> K[Performance Tests]
```

### Test File Structure

```
tests/
├── unit/
│   ├── activities_test.go
│   ├── handlers_test.go
│   └── database_test.go
├── integration/
│   ├── workflow_test.go
│   └── api_test.go
└── e2e/
    ├── order_flow_test.go
    └── performance_test.go
```

This code structure documentation provides a comprehensive overview of the project organization, architectural patterns, and implementation strategies used in the Temporal Order Processing POC.