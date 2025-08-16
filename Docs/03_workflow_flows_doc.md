# Workflow Flows Documentation

## Overview

This document describes the workflow execution patterns, business logic flows, and state transitions in the Temporal Order Processing POC.

## Order Processing Workflow

### Main Workflow Flow

```mermaid
flowchart TD
    A[Start Workflow] --> B[Validate & Reserve Inventory]
    B --> C{Inventory Available?}
    C -->|Yes| D[Create Order Record]
    C -->|No| E[Workflow Failed]
    
    D --> F[Process Payment]
    F --> G{Payment Successful?}
    
    G -->|Yes| H[Update Order Status: Confirmed]
    G -->|No| I[Cancel Order]
    
    H --> J[Schedule Shipment]
    J --> K{Shipment Scheduled?}
    
    K -->|Yes| L[Wait 10 seconds]
    K -->|No| M[Order Confirmed but Not Shipped]
    
    L --> N[Update Order Status: Shipped]
    N --> O[Workflow Completed]
    
    I --> P[Restore Inventory]
    P --> Q[Workflow Failed with Compensation]
    
    style A fill:#e3f2fd
    style O fill:#e8f5e8
    style E fill:#ffebee
    style Q fill:#fff3e0
```

### Activity Sequence Diagram

```mermaid
sequenceDiagram
    participant W as Workflow
    participant IA as Inventory Activity
    participant OA as Order Activity
    participant PA as Payment Activity
    participant SA as Shipment Activity
    participant DB as Database

    W->>IA: ValidateAndReserveInventory
    IA->>DB: Check product availability
    DB-->>IA: Inventory data
    IA->>DB: Reserve inventory
    DB-->>IA: Success
    IA-->>W: Inventory reserved

    W->>OA: CreateOrderRecord
    OA->>DB: Insert order
    DB-->>OA: Order created
    OA-->>W: Order record created

    W->>PA: ProcessPayment
    PA->>DB: Create payment record
    PA->>PA: Simulate payment processing
    PA->>DB: Update payment status
    PA-->>W: Payment processed

    W->>OA: UpdateOrderStatus(confirmed)
    OA->>DB: Update order status
    OA-->>W: Status updated

    W->>SA: ScheduleShipment
    SA->>SA: Simulate logistics API
    SA-->>W: Shipment scheduled

    W->>W: Sleep(10 seconds)

    W->>OA: UpdateOrderStatus(shipped)
    OA->>DB: Update order status
    OA-->>W: Final status updated
```

## Compensation Flow (Saga Pattern)

### Payment Failure Compensation

```mermaid
flowchart TD
    A[Payment Activity Fails] --> B[Log Payment Failure]
    B --> C[Execute Compensation Activities]
    C --> D[Update Order Status: Cancelled]
    C --> E[Restore Reserved Inventory]
    
    D --> F{Order Cancellation Successful?}
    E --> G{Inventory Restoration Successful?}
    
    F -->|Yes| H[Order Properly Cancelled]
    F -->|No| I[Log Cancellation Error]
    
    G -->|Yes| J[Inventory Restored]
    G -->|No| K[Log Restoration Error]
    
    H --> L[Compensation Completed]
    J --> L
    I --> M[Partial Compensation]
    K --> M
    
    style A fill:#ffebee
    style L fill:#e8f5e8
    style M fill:#fff3e0
```

### Compensation Sequence

```mermaid
sequenceDiagram
    participant W as Workflow
    participant PA as Payment Activity
    participant OA as Order Activity
    participant IA as Inventory Activity
    participant DB as Database

    Note over W: Payment processing fails
    W->>PA: ProcessPayment
    PA-->>W: Error: Payment failed

    Note over W: Start compensation
    W->>OA: UpdateOrderStatus(cancelled)
    OA->>DB: Update order to cancelled
    DB-->>OA: Success
    OA-->>W: Order cancelled

    W->>IA: RestoreInventory
    IA->>DB: Restore reserved inventory
    DB-->>IA: Inventory restored
    IA-->>W: Compensation complete

    Note over W: Workflow ends with failure but clean state
```

## State Transitions

### Order Status Flow

```mermaid
stateDiagram-v2
    [*] --> Pending: Order Created
    Pending --> Confirmed: Payment Successful
    Pending --> Cancelled: Payment Failed
    Confirmed --> Shipped: Shipment Processed
    Cancelled --> [*]: Workflow Complete
    Shipped --> [*]: Workflow Complete
    
    note right of Pending: Inventory reserved\nPayment processing
    note right of Confirmed: Payment completed\nShipment scheduled
    note right of Cancelled: Inventory restored\nCompensation complete
    note right of Shipped: Final state\nOrder fulfilled
```

### Payment Status Flow

```mermaid
stateDiagram-v2
    [*] --> Processing: Payment Record Created
    Processing --> Completed: Payment Successful (90%)
    Processing --> Failed: Payment Failed (10%)
    Failed --> [*]: Compensation Triggered
    Completed --> [*]: Order Continues
    
    note right of Processing: Simulated external\npayment processing
    note right of Completed: Payment successful\nOrder confirmed
    note right of Failed: Payment failed\nOrder cancelled
```

### Inventory Status Flow

```mermaid
stateDiagram-v2
    Available --> Reserved: Inventory Check Passed
    Reserved --> Committed: Order Confirmed
    Reserved --> Restored: Order Cancelled
    Committed --> [*]: Order Complete
    Restored --> Available: Compensation Complete
    
    note right of Reserved: Quantity decremented\nTemporary hold
    note right of Committed: Permanent allocation\nOrder fulfilled
    note right of Restored: Quantity incremented\nCompensation applied
```

## Activity Details

### ValidateAndReserveInventory Activity

```mermaid
flowchart TD
    A[Start Activity] --> B[Get Product Info]
    B --> C{Product Exists?}
    C -->|No| D[Return Error: Product Not Found]
    C -->|Yes| E[Check Available Quantity]
    E --> F{Sufficient Inventory?}
    F -->|No| G[Return Error: Insufficient Inventory]
    F -->|Yes| H[Decrement Inventory]
    H --> I{Update Successful?}
    I -->|No| J[Return Database Error]
    I -->|Yes| K[Return Success]
    
    style D fill:#ffebee
    style G fill:#ffebee
    style J fill:#ffebee
    style K fill:#e8f5e8
```

**Input**: `{ProductID, Quantity}`
**Output**: `Success/Error`
**Side Effects**: Inventory quantity decremented

### ProcessPayment Activity

```mermaid
flowchart TD
    A[Start Payment Processing] --> B{Payment Record Exists?}
    B -->|Yes| C[Check Payment Status]
    B -->|No| D[Create Payment Record]
    
    C --> E{Status = Completed?}
    E -->|Yes| F[Return Success]
    E -->|No| G[Continue Processing]
    
    D --> H[Set Status: Processing]
    H --> I[Simulate Payment API Call]
    G --> I
    I --> J[Random Success/Failure 90/10]
    J --> K{Payment Successful?}
    K -->|Yes| L[Update Status: Completed]
    K -->|No| M[Update Status: Failed]
    L --> N[Return Success]
    M --> O[Return Payment Error]
    
    style F fill:#e8f5e8
    style N fill:#e8f5e8
    style O fill:#ffebee
```

**Input**: `{OrderID, PaymentID, Amount, Provider}`
**Output**: `Success/Payment Error`
**Side Effects**: Payment record created/updated

### ScheduleShipment Activity

```mermaid
flowchart TD
    A[Start Shipment Scheduling] --> B[Simulate Logistics API Call]
    B --> C[Random Success/Failure 95/5]
    C --> D{Shipment Scheduled?}
    D -->|Yes| E[Log Success]
    D -->|No| F[Log Failure]
    E --> G[Return Success]
    F --> H[Return Shipment Error]
    
    style G fill:#e8f5e8
    style H fill:#ffebee
```

**Input**: `{OrderID}`
**Output**: `Success/Shipment Error`
**Side Effects**: Shipment scheduled with logistics provider

## Retry Policies

### Activity Retry Configuration

```mermaid
flowchart TD
    A[Activity Execution] --> B{Activity Successful?}
    B -->|Yes| C[Continue Workflow]
    B -->|No| D[Check Retry Policy]
    D --> E{Attempts < Max?}
    E -->|Yes| F[Calculate Backoff]
    E -->|No| G[Max Attempts Reached]
    F --> H[Wait Backoff Duration]
    H --> I[Retry Activity]
    I --> B
    G --> J[Activity Failed Permanently]
    
    style C fill:#e8f5e8
    style J fill:#ffebee
```

### Retry Policy Parameters

| Parameter | Value | Description |
|-----------|-------|-------------|
| Initial Interval | 1 second | First retry delay |
| Backoff Coefficient | 2.0 | Exponential backoff multiplier |
| Maximum Interval | 30 seconds | Cap on retry delay |
| Maximum Attempts | 3 | Total retry attempts |

### Retry Backoff Timeline

```mermaid
gantt
    title Activity Retry Timeline
    dateFormat X
    axisFormat %ss
    
    section Attempt 1
    Execute Activity    :0, 2
    
    section Retry 1
    Wait (1s)          :2, 3
    Execute Activity    :3, 5
    
    section Retry 2
    Wait (2s)          :5, 7
    Execute Activity    :7, 9
    
    section Retry 3
    Wait (4s)          :9, 13
    Execute Activity    :13, 15
    
    section Final
    Max Attempts       :15, 16
```

## Error Handling Patterns

### Activity Error Propagation

```mermaid
flowchart TD
    A[Activity Error] --> B{Retryable Error?}
    B -->|Yes| C[Apply Retry Policy]
    B -->|No| D[Permanent Failure]
    C --> E{Retries Exhausted?}
    E -->|No| F[Retry Activity]
    E -->|Yes| G[Propagate to Workflow]
    D --> G
    F --> A
    G --> H[Workflow Error Handling]
    H --> I{Compensation Required?}
    I -->|Yes| J[Execute Compensation]
    I -->|No| K[Fail Workflow]
    J --> L[Saga Pattern Applied]
    
    style D fill:#ffebee
    style J fill:#fff3e0
    style L fill:#e8f5e8
```

### Common Error Types

| Error Type | Handling Strategy | Compensation |
|------------|-------------------|--------------|
| Network Timeout | Retry with backoff | None needed |
| Database Constraint | Immediate failure | Restore data |
| Payment Declined | Immediate failure | Cancel order |
| Inventory Shortage | Immediate failure | None needed |
| External API Error | Retry with circuit breaker | Service-specific |

## Business Logic Patterns

### Saga Pattern Implementation

```mermaid
flowchart TD
    subgraph "Forward Activities"
        A1[Reserve Inventory]
        A2[Create Order]
        A3[Process Payment]
        A4[Schedule Shipment]
    end
    
    subgraph "Compensation Activities"
        C1[Restore Inventory]
        C2[Cancel Order]
        C3[Refund Payment]
        C4[Cancel Shipment]
    end
    
    A1 --> A2
    A2 --> A3
    A3 --> A4
    
    A2 -.->|Failure| C1
    A3 -.->|Failure| C2
    A3 -.->|Failure| C1
    A4 -.->|Failure| C3
    
    style A1 fill:#e3f2fd
    style A2 fill:#e3f2fd
    style A3 fill:#e3f2fd
    style A4 fill:#e3f2fd
    style C1 fill:#ffebee
    style C2 fill:#ffebee
    style C3 fill:#ffebee
    style C4 fill:#ffebee
```

### Idempotency Pattern

```mermaid
flowchart TD
    A[Activity Start] --> B[Check Operation State]
    B --> C{Already Completed?}
    C -->|Yes| D[Return Previous Result]
    C -->|No| E[Execute Operation]
    E --> F[Store Result]
    F --> G[Return New Result]
    
    style D fill:#e8f5e8
    style G fill:#e8f5e8
```

**Implementation Example**:
```go
func (a *Activities) ProcessPayment(ctx context.Context, input PaymentInput) error {
    // Check if payment already processed
    existingPayment, _ := a.db.GetPaymentByID(input.PaymentID)
    if existingPayment != nil && existingPayment.Status == "completed" {
        return nil // Idempotent - already processed
    }
    
    // Process payment...
}
```

## Workflow Execution Timeline

### Successful Order Timeline

```mermaid
gantt
    title Successful Order Processing Timeline
    dateFormat X
    axisFormat %ss
    
    section Workflow Start
    Start Workflow         :0, 1
    
    section Inventory
    Validate Inventory     :1, 2
    Reserve Inventory      :2, 3
    
    section Order
    Create Order Record    :3, 4
    
    section Payment
    Create Payment         :4, 5
    Process Payment        :5, 7
    Update Payment Status  :7, 8
    
    section Confirmation
    Update Order Confirmed :8, 9
    
    section Shipment
    Schedule Shipment      :9, 10
    Wait Processing        :10, 20
    Update Order Shipped   :20, 21
    
    section Complete
    Workflow Complete      :21, 22
```

### Failed Order with Compensation Timeline

```mermaid
gantt
    title Failed Order with Compensation Timeline
    dateFormat X
    axisFormat %ss
    
    section Workflow Start
    Start Workflow         :0, 1
    
    section Inventory
    Validate Inventory     :1, 2
    Reserve Inventory      :2, 3
    
    section Order
    Create Order Record    :3, 4
    
    section Payment Failure
    Create Payment         :4, 5
    Process Payment        :5, 7
    Payment Fails          :7, 8
    
    section Compensation
    Cancel Order           :8, 9
    Restore Inventory      :9, 10
    
    section Complete
    Workflow Failed        :10, 11
```

## Concurrent Workflow Handling

### Multiple Order Processing

```mermaid
sequenceDiagram
    participant C1 as Client 1
    participant C2 as Client 2
    participant C3 as Client 3
    participant API as API Service
    participant TS as Temporal Server
    participant W1 as Worker 1
    participant W2 as Worker 2
    participant DB as Database

    par Order 1
        C1->>API: Create Order A
        API->>TS: Start Workflow A
        TS->>W1: Process Order A
        W1->>DB: Reserve Inventory A
    and Order 2
        C2->>API: Create Order B
        API->>TS: Start Workflow B
        TS->>W2: Process Order B
        W2->>DB: Reserve Inventory B
    and Order 3
        C3->>API: Create Order C
        API->>TS: Start Workflow C
        TS->>W1: Process Order C
        W1->>DB: Check Inventory C
        W1->>DB: Insufficient Inventory
    end
    
    Note over W1,W2: Concurrent execution with database consistency
```

### Inventory Contention Handling

```mermaid
flowchart TD
    A[Multiple Orders for Same Product] --> B[Database Transaction Lock]
    B --> C[First Order Checks Inventory]
    C --> D{Sufficient Stock?}
    D -->|Yes| E[Reserve Inventory]
    D -->|No| F[Order Fails]
    E --> G[Release Lock]
    F --> G
    G --> H[Next Order Processes]
    H --> I[Repeat for Each Order]
    
    style E fill:#e8f5e8
    style F fill:#ffebee
```

## Monitoring and Observability

### Workflow Metrics

```mermaid
graph TD
    subgraph "Workflow Metrics"
        WM1[Workflow Start Rate]
        WM2[Workflow Success Rate]
        WM3[Workflow Duration]
        WM4[Workflow Failure Rate]
    end
    
    subgraph "Activity Metrics"
        AM1[Activity Duration]
        AM2[Activity Retry Count]
        AM3[Activity Success Rate]
        AM4[Activity Error Types]
    end
    
    subgraph "Business Metrics"
        BM1[Order Volume]
        BM2[Payment Success Rate]
        BM3[Inventory Turnover]
        BM4[Shipment Success Rate]
    end
    
    subgraph "System Metrics"
        SM1[Task Queue Backlog]
        SM2[Worker Utilization]
        SM3[Database Connection Pool]
        SM4[Response Times]
    end
```

### Workflow Event Tracking

```mermaid
sequenceDiagram
    participant W as Workflow
    participant TS as Temporal Server
    participant M as Monitoring System
    participant A as Alerting

    W->>TS: Workflow Started
    TS->>M: Event: WorkflowStarted
    
    W->>TS: Activity Completed
    TS->>M: Event: ActivityCompleted
    
    W->>TS: Workflow Failed
    TS->>M: Event: WorkflowFailed
    M->>A: Trigger Alert
    
    W->>TS: Workflow Completed
    TS->>M: Event: WorkflowCompleted
    M->>M: Update Success Metrics
```

## Testing Patterns

### Workflow Testing Strategy

```mermaid
flowchart TD
    A[Unit Tests] --> B[Activity Tests]
    A --> C[Workflow Logic Tests]
    B --> D[Integration Tests]
    C --> D
    D --> E[End-to-End Tests]
    E --> F[Performance Tests]
    F --> G[Chaos Testing]
    
    style A fill:#e3f2fd
    style D fill:#fff3e0
    style G fill:#ffebee
```

### Test Scenarios

| Test Type | Scenario | Expected Outcome |
|-----------|----------|------------------|
| Happy Path | Valid order with sufficient inventory | Order shipped successfully |
| Inventory Shortage | Order quantity > available stock | Order fails immediately |
| Payment Failure | Simulated payment decline | Order cancelled, inventory restored |
| Partial Failure | Shipment scheduling fails | Order confirmed but not shipped |
| Retry Testing | Temporary database unavailability | Activities retry and succeed |
| Idempotency | Duplicate activity execution | No side effects, consistent results |

### Test Data Flow

```mermaid
flowchart LR
    A[Test Input] --> B[Workflow Execution]
    B --> C[Activity Execution]
    C --> D[Database Changes]
    D --> E[Workflow Completion]
    E --> F[Assertion Verification]
    F --> G[Test Result]
    
    style A fill:#e3f2fd
    style G fill:#e8f5e8
```

## Advanced Patterns

### Child Workflows

```mermaid
flowchart TD
    A[Parent: Order Processing] --> B[Child: Payment Processing]
    A --> C[Child: Inventory Management]
    A --> D[Child: Shipping Workflow]
    
    B --> E[Payment Activities]
    C --> F[Inventory Activities]
    D --> G[Shipping Activities]
    
    E --> H[Parent Continues]
    F --> H
    G --> H
```

### Signal Handling

```mermaid
sequenceDiagram
    participant C as Client
    participant API as API Service
    participant W as Workflow
    participant A as Activities

    W->>W: Processing Order
    C->>API: Cancel Order Request
    API->>W: Send Cancel Signal
    W->>W: Handle Cancel Signal
    W->>A: Execute Cancellation Activities
    A-->>W: Cancellation Complete
    W->>W: Workflow Terminated
```

### Query Implementation

```mermaid
flowchart TD
    A[Query Request] --> B[Workflow Query Handler]
    B --> C[Get Current State]
    C --> D[Return Status Information]
    D --> E[Client Receives Real-time Status]
    
    style E fill:#e8f5e8
```

This comprehensive workflow documentation provides detailed insights into the execution patterns, state management, and business logic flows within the Temporal Order Processing POC.