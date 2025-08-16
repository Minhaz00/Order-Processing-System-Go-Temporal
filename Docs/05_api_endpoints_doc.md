# API Endpoints Documentation

## Base URL

```
Development: http://localhost:8000
Production: https://your-domain.com
```

## API Overview

### API Architecture

```mermaid
graph TB
    subgraph "Client Layer"
        CLI[CLI Tools]
        WEB[Web Applications]
        MOB[Mobile Apps]
    end
    
    subgraph "API Gateway"
        LB[Load Balancer]
        CORS[CORS Middleware]
        AUTH[Authentication]
        RATE[Rate Limiting]
    end
    
    subgraph "REST API"
        HEALTH[Health Endpoints]
        ORDER[Order Endpoints]
        WORKFLOW[Workflow Endpoints]
        INVENTORY[Inventory Endpoints]
    end
    
    subgraph "Backend Services"
        WF[Workflow Engine]
        DB[Database]
        QUEUE[Message Queue]
    end
    
    CLI --> LB
    WEB --> LB
    MOB --> LB
    
    LB --> CORS
    CORS --> AUTH
    AUTH --> RATE
    
    RATE --> HEALTH
    RATE --> ORDER
    RATE --> WORKFLOW
    RATE --> INVENTORY
    
    ORDER --> WF
    ORDER --> DB
    WORKFLOW --> WF
    INVENTORY --> DB
```

## Authentication

### API Key Authentication (Recommended for Production)

```http
Authorization: Bearer your-api-key
```

### Request Headers

```http
Content-Type: application/json
Accept: application/json
X-Request-ID: unique-request-id (optional)
```

## Health Check Endpoints

### GET /health

Check API service health status.

#### Request
```http
GET /health
```

#### Response
```json
{
  "status": "healthy",
  "timestamp": "2025-08-16T14:30:00Z",
  "version": "1.0.0",
  "checks": {
    "database": "healthy",
    "temporal": "healthy"
  }
}
```

#### Status Codes
- `200 OK` - Service is healthy
- `503 Service Unavailable` - Service is unhealthy

---

## Order Management Endpoints

### POST /api/v1/orders

Create a new order and start the processing workflow.

#### Request

```http
POST /api/v1/orders
Content-Type: application/json

{
  "user_id": "user123",
  "product_id": "PROD001",
  "quantity": 2
}
```

#### Request Schema

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `user_id` | string | Yes | Unique user identifier |
| `product_id` | string | Yes | Product identifier (PROD001, PROD002, PROD003) |
| `quantity` | integer | Yes | Order quantity (minimum: 1) |

#### Response

```json
{
  "order_id": "ORD-f47ac10b-58cc-4372-a567-0e02b2c3d479",
  "message": "Order processing started successfully"
}
```

#### Response Headers

```http
X-Workflow-ID: ORD-f47ac10b-58cc-4372-a567-0e02b2c3d479
X-Workflow-Run-ID: ac6edfe7-a945-478e-8da0-da2fbcb736e0
```

#### Status Codes
- `201 Created` - Order created successfully
- `400 Bad Request` - Invalid request data
- `404 Not Found` - Product not found
- `422 Unprocessable Entity` - Insufficient inventory
- `500 Internal Server Error` - Server error

#### Error Responses

```json
// Bad Request
{
  "error": "Key: 'CreateOrderRequest.Quantity' Error:Field validation for 'Quantity' failed on the 'min' tag"
}

// Insufficient Inventory
{
  "error": "Insufficient inventory",
  "available": 5,
  "requested": 10
}

// Product Not Found
{
  "error": "Product not found"
}
```

### GET /api/v1/orders

Retrieve all orders.

#### Request
```http
GET /api/v1/orders
```

#### Query Parameters

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `limit` | integer | 50 | Maximum number of orders to return |
| `offset` | integer | 0 | Number of orders to skip |
| `status` | string | - | Filter by order status |
| `user_id` | string | - | Filter by user ID |

#### Response

```json
{
  "orders": [
    {
      "id": 1,
      "order_id": "ORD-f47ac10b-58cc-4372-a567-0e02b2c3d479",
      "user_id": "user123",
      "product_id": "PROD001",
      "quantity": 2,
      "amount": 1999.98,
      "status": "shipped",
      "created_at": "2025-08-16T14:30:00Z",
      "updated_at": "2025-08-16T14:30:45Z"
    }
  ],
  "total": 1,
  "limit": 50,
  "offset": 0
}
```

### GET /api/v1/orders/{orderID}

Retrieve a specific order by ID.

#### Request
```http
GET /api/v1/orders/ORD-f47ac10b-58cc-4372-a567-0e02b2c3d479
```

#### Response

```json
{
  "id": 1,
  "order_id": "ORD-f47ac10b-58cc-4372-a567-0e02b2c3d479",
  "user_id": "user123",
  "product_id": "PROD001",
  "quantity": 2,
  "amount": 1999.98,
  "status": "shipped",
  "created_at": "2025-08-16T14:30:00Z",
  "updated_at": "2025-08-16T14:30:45Z"
}
```

#### Status Codes
- `200 OK` - Order found
- `404 Not Found` - Order not found

### GET /api/v1/orders/{orderID}/status

Get the current status of an order.

#### Request
```http
GET /api/v1/orders/ORD-f47ac10b-58cc-4372-a567-0e02b2c3d479/status
```

#### Response

```json
{
  "order_id": "ORD-f47ac10b-58cc-4372-a567-0e02b2c3d479",
  "status": "shipped",
  "updated_at": "2025-08-16T14:30:45Z"
}
```

#### Order Status Values

| Status | Description |
|--------|-------------|
| `pending` | Order created, payment processing |
| `confirmed` | Payment successful, order confirmed |
| `shipped` | Order shipped to customer |
| `cancelled` | Order cancelled due to payment failure |

---

## Workflow Management Endpoints

### GET /api/v1/workflows/{workflowID}

Get the status and details of a Temporal workflow.

#### Request
```http
GET /api/v1/workflows/ORD-f47ac10b-58cc-4372-a567-0e02b2c3d479
```

#### Response

```json
{
  "workflow_id": "ORD-f47ac10b-58cc-4372-a567-0e02b2c3d479",
  "run_id": "ac6edfe7-a945-478e-8da0-da2fbcb736e0",
  "status": "Completed",
  "start_time": "2025-08-16T14:30:00Z",
  "close_time": "2025-08-16T14:30:45Z",
  "execution_duration": "45.123456789s"
}
```

#### Workflow Status Values

| Status | Description |
|--------|-------------|
| `Running` | Workflow is currently executing |
| `Completed` | Workflow completed successfully |
| `Failed` | Workflow failed |
| `Cancelled` | Workflow was cancelled |
| `Terminated` | Workflow was terminated |
| `ContinuedAsNew` | Workflow continued as new |
| `TimedOut` | Workflow timed out |

#### Status Codes
- `200 OK` - Workflow found
- `404 Not Found` - Workflow not found

### POST /api/v1/workflows/{workflowID}/signal

Send a signal to a running workflow.

#### Request
```http
POST /api/v1/workflows/ORD-f47ac10b-58cc-4372-a567-0e02b2c3d479/signal
Content-Type: application/json

{
  "signal_name": "cancel_order",
  "data": {
    "reason": "customer_request",
    "timestamp": "2025-08-16T14:35:00Z"
  }
}
```

#### Request Schema

| Field | Type | Required | Description |
|-------|------|----------|-------------|
| `signal_name` | string | Yes | Name of the signal to send |
| `data` | object | No | Signal payload data |

#### Response

```json
{
  "message": "Signal sent successfully",
  "signal_name": "cancel_order",
  "workflow_id": "ORD-f47ac10b-58cc-4372-a567-0e02b2c3d479"
}
```

#### Status Codes
- `200 OK` - Signal sent successfully
- `400 Bad Request` - Invalid signal data
- `404 Not Found` - Workflow not found
- `500 Internal Server Error` - Failed to send signal

---

## Inventory Management Endpoints

### GET /api/v1/inventory/{productID}

Get inventory information for a specific product.

#### Request
```http
GET /api/v1/inventory/PROD001
```

#### Response

```json
{
  "id": 1,
  "product_id": "PROD001",
  "name": "Laptop",
  "quantity": 8,
  "price": 999.99,
  "updated_at": "2025-08-16T14:30:45Z"
}
```

#### Status Codes
- `200 OK` - Product found
- `404 Not Found` - Product not found

### GET /api/v1/inventory

Get all inventory items.

#### Request
```http
GET /api/v1/inventory
```

#### Query Parameters

| Parameter | Type | Default | Description |
|-----------|------|---------|-------------|
| `limit` | integer | 50 | Maximum number of items to return |
| `offset` | integer | 0 | Number of items to skip |
| `low_stock` | boolean | false | Show only low stock items |
| `threshold` | integer | 10 | Low stock threshold |

#### Response

```json
{
  "inventory": [
    {
      "id": 1,
      "product_id": "PROD001",
      "name": "Laptop",
      "quantity": 8,
      "price": 999.99,
      "updated_at": "2025-08-16T14:30:45Z"
    },
    {
      "id": 2,
      "product_id": "PROD002",
      "name": "Mouse",
      "quantity": 47,
      "price": 29.99,
      "updated_at": "2025-08-16T14:25:30Z"
    }
  ],
  "total": 2
}
```

---

## Request/Response Flow

### Order Creation Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant API as API Service
    participant DB as Database
    participant TS as Temporal Server
    participant W as Worker

    C->>API: POST /api/v1/orders
    API->>DB: Get product info
    DB-->>API: Product details
    API->>DB: Check inventory
    DB-->>API: Inventory available
    API->>TS: Start workflow
    TS-->>API: Workflow started
    API-->>C: 201 Created + Order ID
    
    Note over TS,W: Async workflow execution
    TS->>W: Execute activities
    W->>DB: Process order
    W->>DB: Update status
```

### Workflow Status Check Flow

```mermaid
sequenceDiagram
    participant C as Client
    participant API as API Service
    participant TS as Temporal Server

    C->>API: GET /api/v1/workflows/{id}
    API->>TS: DescribeWorkflowExecution
    TS-->>API: Workflow details
    API-->>C: 200 OK + Status
```

## Error Handling

### Standard Error Response Format

```json
{
  "error": "Error message",
  "code": "ERROR_CODE",
  "details": {
    "field": "specific field that caused error",
    "value": "invalid value"
  },
  "timestamp": "2025-08-16T14:30:00Z",
  "path": "/api/v1/orders",
  "request_id": "req-123456789"
}
```

### Common Error Codes

| HTTP Status | Error Code | Description |
|-------------|------------|-------------|
| 400 | `INVALID_REQUEST` | Request validation failed |
| 401 | `UNAUTHORIZED` | Authentication required |
| 403 | `FORBIDDEN` | Access denied |
| 404 | `NOT_FOUND` | Resource not found |
| 409 | `CONFLICT` | Resource conflict |
| 422 | `UNPROCESSABLE_ENTITY` | Business logic violation |
| 429 | `RATE_LIMITED` | Too many requests |
| 500 | `INTERNAL_ERROR` | Server error |
| 503 | `SERVICE_UNAVAILABLE` | Service temporarily unavailable |

## Rate Limiting

### Rate Limit Headers

```http
X-RateLimit-Limit: 1000
X-RateLimit-Remaining: 999
X-RateLimit-Reset: 1629123600
X-RateLimit-Window: 3600
```

### Rate Limit Response

```json
{
  "error": "Rate limit exceeded",
  "code": "RATE_LIMITED",
  "retry_after": 3600,
  "limit": 1000,
  "window": 3600
}
```

## Pagination

### Pagination Parameters

| Parameter | Type | Default | Max | Description |
|-----------|------|---------|-----|-------------|
| `limit` | integer | 50 | 1000 | Items per page |
| `offset` | integer | 0 | - | Items to skip |
| `cursor` | string | - | - | Cursor-based pagination |

### Pagination Response

```json
{
  "data": [...],
  "pagination": {
    "limit": 50,
    "offset": 0,
    "total": 150,
    "has_more": true,
    "next_offset": 50,
    "next_cursor": "eyJpZCI6MTAwfQ=="
  }
}
```

## API Testing

### cURL Examples

#### Create Order
```bash
curl -X POST http://localhost:8000/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "user123",
    "product_id": "PROD001",
    "quantity": 1
  }'
```

#### Get Order Status
```bash
curl http://localhost:8000/api/v1/orders/ORD-12345/status
```

#### Check Workflow
```bash
curl http://localhost:8000/api/v1/workflows/ORD-12345
```

#### Get Inventory
```bash
curl http://localhost:8000/api/v1/inventory/PROD001
```

### Test Scenarios

#### Happy Path Test
```bash
# 1. Check inventory
curl http://localhost:8000/api/v1/inventory/PROD001

# 2. Create order
ORDER_RESPONSE=$(curl -s -X POST http://localhost:8000/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id": "test_user", "product_id": "PROD001", "quantity": 1}')

ORDER_ID=$(echo $ORDER_RESPONSE | jq -r '.order_id')

# 3. Check workflow status
curl http://localhost:8000/api/v1/workflows/$ORDER_ID

# 4. Wait and check final status
sleep 15
curl http://localhost:8000/api/v1/orders/$ORDER_ID/status
```

#### Error Scenarios

```bash
# Test insufficient inventory
curl -X POST http://localhost:8000/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "test_user",
    "product_id": "PROD001",
    "quantity": 999
  }'

# Test invalid product
curl -X POST http://localhost:8000/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "test_user",
    "product_id": "INVALID",
    "quantity": 1
  }'
```

## API Versioning

### URL Versioning
```http
GET /api/v1/orders
GET /api/v2/orders
```

### Header Versioning
```http
GET /api/orders
API-Version: v1
```

### Backward Compatibility

- V1 endpoints remain stable
- Deprecated endpoints return warnings
- Breaking changes require new version
- Migration guides provided

## Performance Considerations

### Response Times

| Endpoint | Expected Response Time |
|----------|----------------------|
| GET /health | < 100ms |
| POST /api/v1/orders | < 500ms |
| GET /api/v1/orders | < 200ms |
| GET /api/v1/workflows/{id} | < 300ms |

### Optimization Strategies

- Database query optimization
- Response caching
- Connection pooling
- Async workflow processing
- CDN for static assets

## Security

### Input Validation

- Request size limits
- Parameter validation
- SQL injection prevention
- XSS protection
- CORS configuration

### Authentication & Authorization

```http
# API Key
Authorization: Bearer api_key_here

# JWT Token
Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

### Security Headers

```http
Content-Security-Policy: default-src 'self'
X-Frame-Options: DENY
X-Content-Type-Options: nosniff
Strict-Transport-Security: max-age=31536000
```

This comprehensive API documentation provides all necessary information for integrating with the Temporal Order Processing POC system.