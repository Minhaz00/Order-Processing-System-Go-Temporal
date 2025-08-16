# System Architecture

## Overview

The Temporal Order Processing POC demonstrates a microservices architecture with workflow orchestration, featuring distributed transaction management, compensation patterns, and robust error handling.

## High-Level Architecture

```mermaid
graph TB
    subgraph "Client Layer"
        C[REST Client]
        UI[Temporal Web UI]
    end
    
    subgraph "Application Layer"
        API[API Service<br/>:8000]
        W[Temporal Worker]
    end
    
    subgraph "Orchestration Layer"
        TS[Temporal Server<br/>:7233]
        TW[Temporal Web UI<br/>:8080]
    end
    
    subgraph "Data Layer"
        PG[(PostgreSQL<br/>:5432)]
        TS_DB[(Temporal DB)]
    end
    
    C --> API
    UI --> TW
    TW --> TS
    API --> TS
    W --> TS
    W --> PG
    API --> PG
    TS --> TS_DB
    
    style API fill:#e1f5fe
    style W fill:#f3e5f5
    style TS fill:#fff3e0
    style PG fill:#e8f5e8
```

## Component Overview

### API Service
- **Purpose**: REST API gateway for order management
- **Technology**: Go + Gin framework
- **Port**: 8000
- **Responsibilities**:
  - Handle HTTP requests
  - Start Temporal workflows
  - Query order and inventory data
  - Provide workflow status endpoints

### Temporal Worker
- **Purpose**: Execute workflow activities
- **Technology**: Go + Temporal SDK
- **Responsibilities**:
  - Process workflow activities
  - Handle database operations
  - Execute business logic
  - Manage compensation logic

### Temporal Server
- **Purpose**: Workflow orchestration engine
- **Technology**: Temporal Server
- **Port**: 7233
- **Responsibilities**:
  - Workflow state management
  - Activity scheduling
  - Retry coordination
  - Event sourcing

### PostgreSQL Database
- **Purpose**: Application data storage
- **Technology**: PostgreSQL 15
- **Port**: 5432
- **Responsibilities**:
  - Store orders, payments, inventory
  - Ensure data consistency
  - Support ACID transactions

## Service Communication

```mermaid
sequenceDiagram
    participant C as Client
    participant API as API Service
    participant TS as Temporal Server
    participant W as Worker
    participant DB as PostgreSQL

    C->>API: POST /api/v1/orders
    API->>TS: Start Workflow
    TS->>W: Schedule Activity
    W->>DB: Database Operations
    DB-->>W: Response
    W-->>TS: Activity Result
    TS-->>API: Workflow Started
    API-->>C: Order Created
    
    Note over TS,W: Workflow continues asynchronously
    TS->>W: Next Activity
    W->>DB: More Operations
```

## Data Flow Architecture

```mermaid
graph LR
    subgraph "Request Flow"
        REQ[HTTP Request] --> VAL[Validation]
        VAL --> WF[Start Workflow]
    end
    
    subgraph "Workflow Execution"
        WF --> INV[Inventory Check]
        INV --> ORD[Create Order]
        ORD --> PAY[Process Payment]
        PAY --> SHIP[Schedule Shipment]
    end
    
    subgraph "Compensation Flow"
        PAY -->|Failure| CANCEL[Cancel Order]
        CANCEL --> RESTORE[Restore Inventory]
    end
    
    subgraph "Data Persistence"
        INV --> DB1[(Inventory)]
        ORD --> DB2[(Orders)]
        PAY --> DB3[(Payments)]
    end
    
    style PAY fill:#ffebee
    style CANCEL fill:#ffebee
    style RESTORE fill:#ffebee
```

## Technology Stack

### Backend Services
- **Language**: Go 1.21
- **Frameworks**: 
  - Gin (REST API)
  - Temporal Go SDK
- **Database**: PostgreSQL 15
- **Orchestration**: Temporal Server

### Infrastructure
- **Containerization**: Docker + Docker Compose
- **Networking**: Docker internal networks
- **Storage**: Docker volumes for persistence

### Development Tools
- **Build System**: Go modules + Make
- **Monitoring**: Temporal Web UI
- **Testing**: cURL, Postman collections

## Scalability Considerations

### Horizontal Scaling
```mermaid
graph TB
    LB[Load Balancer]
    
    subgraph "API Tier"
        API1[API Service 1]
        API2[API Service 2]
        API3[API Service N]
    end
    
    subgraph "Worker Tier"
        W1[Worker 1]
        W2[Worker 2]
        W3[Worker N]
    end
    
    subgraph "Data Tier"
        PG_M[(PostgreSQL Master)]
        PG_R1[(PostgreSQL Read Replica 1)]
        PG_R2[(PostgreSQL Read Replica N)]
    end
    
    LB --> API1
    LB --> API2
    LB --> API3
    
    API1 --> TS[Temporal Server Cluster]
    API2 --> TS
    API3 --> TS
    
    TS --> W1
    TS --> W2
    TS --> W3
    
    W1 --> PG_M
    W2 --> PG_M
    W3 --> PG_M
    
    API1 --> PG_R1
    API2 --> PG_R1
    API3 --> PG_R2
```

### Performance Characteristics
- **API Service**: Stateless, easily scalable
- **Workers**: Scale based on workflow volume
- **Database**: Read replicas for query scaling
- **Temporal**: Built-in clustering support

## Security Architecture

### Network Security
- Internal Docker networks
- Port exposure only where needed
- Service-to-service communication

### Data Security
- Database connection encryption
- Environment variable secrets
- Input validation and sanitization

### Recommended Enhancements
- JWT authentication
- API rate limiting
- TLS/HTTPS termination
- Secrets management system
- Network policies

## Monitoring and Observability

### Built-in Monitoring
- Temporal Web UI for workflow visibility
- Docker logs for service monitoring
- PostgreSQL query logging

### Metrics Collection Points
```mermaid
graph LR
    subgraph "Application Metrics"
        AM1[API Response Times]
        AM2[Workflow Success Rates]
        AM3[Activity Durations]
    end
    
    subgraph "Infrastructure Metrics"
        IM1[Container Resources]
        IM2[Database Performance]
        IM3[Network Latency]
    end
    
    subgraph "Business Metrics"
        BM1[Order Volume]
        BM2[Payment Success Rate]
        BM3[Inventory Turnover]
    end
```

## Deployment Architecture

### Development Environment
- Docker Compose orchestration
- Local development setup
- Integrated testing environment

### Production Considerations
- Kubernetes deployment
- Service mesh integration
- External load balancers
- Managed database services
- Monitoring and alerting systems

## Integration Points

### External Services
- Payment providers (Stripe, PayPal)
- Shipping services (FedEx, UPS)
- Notification services (email, SMS)
- Inventory management systems

### API Integrations
```mermaid
graph TB
    subgraph "Internal APIs"
        ORDER[Order API]
        INV[Inventory API]
        PAY[Payment API]
    end
    
    subgraph "External APIs"
        STRIPE[Stripe API]
        FEDEX[FedEx API]
        EMAIL[Email Service]
    end
    
    ORDER --> STRIPE
    ORDER --> FEDEX
    ORDER --> EMAIL
    INV --> ERP[ERP System]
    PAY --> STRIPE
```

## Failure Scenarios

### System Resilience
- Database connection failures
- Payment service outages
- Network partitions
- Service crashes

### Recovery Mechanisms
- Automatic activity retries
- Workflow compensation
- Circuit breaker patterns
- Graceful degradation

This architecture provides a solid foundation for building production-ready workflow systems with proper separation of concerns, scalability, and fault tolerance.