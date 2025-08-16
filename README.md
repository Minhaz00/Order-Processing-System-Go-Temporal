# Temporal Order Processing POC

A complete proof-of-concept demonstrating Temporal workflows with Go, featuring order processing with automatic compensation, retry logic, and database integration.

## Quick Start

```bash
# Clone and start everything
git clone <repository-url>
cd temporal-poc
make dev

# System will be available at:
# API: http://localhost:8000
# Temporal UI: http://localhost:8080
```

## What This Demonstrates

- **Workflow Orchestration** - Complete order processing lifecycle
- **Compensation Logic** - Automatic rollback when payments fail
- **Retry Mechanisms** - Built-in retry with exponential backoff
- **Database Integration** - PostgreSQL with proper transactions
- **REST API** - Full CRUD operations for orders and inventory

## Architecture

```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│   REST API  │    │   Temporal  │    │ PostgreSQL  │
│   :8000     │◄──►│   :7233     │◄──►│   :5432     │
└─────────────┘    └─────────────┘    └─────────────┘
       │                   │
       │            ┌─────────────┐
       └───────────►│   Worker    │
                    │  Service    │
                    └─────────────┘
```

## Test the System

```bash
# Check inventory
curl http://localhost:8000/api/v1/inventory/PROD001

# Create an order (starts workflow)
curl -X POST http://localhost:8000/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id": "user123", "product_id": "PROD001", "quantity": 1}'

# Watch workflow execution at http://localhost:8080
```

## Workflow Flow

1. **Validate Inventory** → Reserve stock
2. **Create Order** → Record in database  
3. **Process Payment** → 90% success, 10% failure (simulated)
4. **Confirm Order** → Update status
5. **Schedule Shipment** → Logistics integration
6. **Complete** → Order shipped

**On Failure**: Automatically cancels order and restores inventory.

## Project Structure

```
temporal-poc/
├── cmd/
│   ├── api/          # REST API service
│   └── worker/       # Temporal worker
├── workflows/        # Business workflows
├── activities/       # Database operations
├── models/          # Data structures
├── database/        # Database layer
├── handlers/        # HTTP handlers
└── Docs/           # Detailed documentation
```

## Commands

```bash
make dev            # Start development environment
make test-order     # Create a test order
make logs           # View all service logs  
make clean          # Clean up everything
```

## Documentation

- [Architecture Overview](Docs/01-Architecture.md)
- [Setup Guide](Docs/02-Setup-Guide.md) 
- [Workflow Flows](Docs/03-Workflow-Flows.md)
- [API Endpoints](Docs/05-API-Endpoints.md)
- [Deployment](Docs/06-Deployment-Guide.md)
- [Troubleshooting](Docs/07-Troubleshooting.md)

## Requirements

- Docker & Docker Compose
- Go 1.21+ (for local development)
- 4GB RAM minimum

## Production Ready Features

✅ Compensation patterns (Saga)  
✅ Retry policies with backoff  
✅ Database transactions  
✅ Error handling & logging  
✅ Health checks  
✅ Containerized deployment  

---

**Built with**: Go, Temporal, PostgreSQL, Docker