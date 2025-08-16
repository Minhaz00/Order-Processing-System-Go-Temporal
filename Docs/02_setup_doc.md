# Setup Guide

## Prerequisites

### System Requirements
- **Operating System**: Windows 10+, macOS 10.15+, or Linux
- **Memory**: Minimum 4GB RAM (8GB recommended)
- **Storage**: 2GB free disk space
- **Network**: Internet connection for Docker image downloads

### Software Dependencies
- **Docker**: Version 20.0+ 
- **Docker Compose**: Version 2.0+
- **Git**: For repository cloning
- **Make**: For build automation (optional)
- **cURL**: For API testing
- **jq**: For JSON parsing (optional)

### Verification Commands
```bash
# Check Docker installation
docker --version
docker-compose --version

# Check system resources
docker system df
docker system info
```

## Installation Steps

### 1. Project Setup

```bash
# Clone or create project directory
mkdir temporal-poc
cd temporal-poc

# Initialize Go module
go mod init temporal-poc

# Create directory structure
mkdir -p cmd/api cmd/worker models database workflows activities handlers temporal_client temporal docs
```

### 2. File Creation

```mermaid
graph TD
    A[Clone Repository] --> B[Create Directory Structure]
    B --> C[Copy Source Files]
    C --> D[Configure Environment]
    D --> E[Build Services]
    E --> F[Start Services]
    F --> G[Verify Setup]
    
    style A fill:#e3f2fd
    style G fill:#e8f5e8
```

#### Core Configuration Files
1. `docker-compose.yml` - Container orchestration
2. `go.mod` - Go dependencies
3. `init.sql` - Database initialization
4. `Makefile` - Build automation

#### Application Files
1. Source code in respective directories
2. Dockerfile configurations
3. Temporal configuration

### 3. Dependency Installation

```bash
# Download Go dependencies
go mod tidy

# Verify dependencies
go mod verify

# Build locally (optional)
go build ./cmd/api
go build ./cmd/worker
```

## Environment Configuration

### Docker Compose Services

```mermaid
graph TB
    subgraph "Service Dependencies"
        PG[PostgreSQL] --> API[API Service]
        PG --> WORKER[Worker Service]
        PG --> TEMPORAL[Temporal Server]
        TEMPORAL --> API
        TEMPORAL --> WORKER
        TEMPORAL --> WEB[Temporal Web UI]
    end
    
    subgraph "Health Checks"
        PG --> HC1[Database Health]
        TEMPORAL --> HC2[Temporal Health]
        API --> HC3[API Health]
    end
```

### Environment Variables

| Service | Variable | Default | Description |
|---------|----------|---------|-------------|
| API/Worker | `DB_HOST` | postgres | Database hostname |
| API/Worker | `DB_PORT` | 5432 | Database port |
| API/Worker | `DB_USER` | postgres | Database username |
| API/Worker | `DB_PASSWORD` | password | Database password |
| API/Worker | `DB_NAME` | orders_db | Database name |
| API/Worker | `TEMPORAL_HOST` | temporal:7233 | Temporal server address |
| Temporal | `DB` | postgres12 | Temporal database driver |
| Temporal | `POSTGRES_SEEDS` | postgres | PostgreSQL host for Temporal |

### Port Configuration

| Service | Port | Purpose |
|---------|------|---------|
| API Service | 8000 | REST API endpoints |
| Temporal Server | 7233 | gRPC API |
| Temporal Web UI | 8080 | Web interface |
| PostgreSQL | 5432 | Database connections |

## Build and Deployment

### Development Environment

```bash
# Quick start (recommended)
make dev

# Manual steps
docker-compose build
docker-compose up -d
make wait
```

### Build Process Flow

```mermaid
sequenceDiagram
    participant DEV as Developer
    participant MAKE as Make
    participant DOCKER as Docker
    participant SERVICES as Services

    DEV->>MAKE: make dev
    MAKE->>DOCKER: docker-compose build
    DOCKER->>DOCKER: Build API image
    DOCKER->>DOCKER: Build Worker image
    MAKE->>DOCKER: docker-compose up -d
    DOCKER->>SERVICES: Start PostgreSQL
    DOCKER->>SERVICES: Start Temporal
    DOCKER->>SERVICES: Start API Service
    DOCKER->>SERVICES: Start Worker
    DOCKER->>SERVICES: Start Web UI
    MAKE->>SERVICES: Health checks
    SERVICES-->>DEV: Ready for use
```

### Production Deployment

#### Docker Images
```bash
# Build production images
docker build -f Dockerfile.api -t temporal-poc-api:latest .
docker build -f Dockerfile.worker -t temporal-poc-worker:latest .

# Push to registry
docker tag temporal-poc-api:latest your-registry/temporal-poc-api:latest
docker push your-registry/temporal-poc-api:latest
```

#### Kubernetes Deployment
```yaml
# Example Kubernetes configuration
apiVersion: apps/v1
kind: Deployment
metadata:
  name: temporal-poc-api
spec:
  replicas: 3
  selector:
    matchLabels:
      app: temporal-poc-api
  template:
    metadata:
      labels:
        app: temporal-poc-api
    spec:
      containers:
      - name: api
        image: your-registry/temporal-poc-api:latest
        ports:
        - containerPort: 8000
        env:
        - name: DB_HOST
          value: "postgres-service"
        - name: TEMPORAL_HOST
          value: "temporal-service:7233"
```

## Verification and Testing

### Service Health Checks

```bash
# Check all services are running
docker-compose ps

# Verify specific service health
curl http://localhost:8000/health
curl http://localhost:8080

# Check database connectivity
docker exec -it temporal-poc-postgres-1 pg_isready -U postgres
```

### Service Status Verification

```mermaid
graph TD
    A[Start Services] --> B{PostgreSQL Ready?}
    B -->|No| C[Wait 5 seconds]
    C --> B
    B -->|Yes| D{Temporal Ready?}
    D -->|No| E[Wait 10 seconds]
    E --> D
    D -->|Yes| F{API Ready?}
    F -->|No| G[Check logs]
    G --> F
    F -->|Yes| H[System Ready]
    
    style H fill:#e8f5e8
    style G fill:#ffebee
```

### Initial Testing

```bash
# Test API endpoints
make test-inventory
make test-order

# View workflow execution
open http://localhost:8080
```

## Troubleshooting

### Common Issues

#### Port Conflicts
```bash
# Check port usage
netstat -tulpn | grep :8000
netstat -tulpn | grep :7233

# Kill conflicting processes
sudo kill -9 $(lsof -ti:8000)
```

#### Service Startup Issues
```bash
# Check service logs
make logs
make logs-api
make logs-worker
make logs-temporal

# Restart specific service
docker-compose restart api-service
```

#### Database Connection Issues
```bash
# Check PostgreSQL status
docker-compose logs postgres

# Connect to database manually
docker exec -it temporal-poc-postgres-1 psql -U postgres -d orders_db
```

### Debug Commands

```bash
# Service status
docker-compose ps

# Resource usage
docker stats

# Network inspection
docker network ls
docker network inspect temporal-poc_default

# Volume inspection
docker volume ls
docker volume inspect temporal-poc_postgres_data
```

### Log Analysis

```bash
# Follow all logs
docker-compose logs -f

# Filter specific errors
docker-compose logs | grep ERROR

# Service-specific logs
docker-compose logs -f api-service
docker-compose logs -f worker
docker-compose logs -f temporal
```

## Performance Tuning

### Database Optimization
```sql
-- PostgreSQL tuning for development
ALTER SYSTEM SET shared_buffers = '256MB';
ALTER SYSTEM SET effective_cache_size = '1GB';
ALTER SYSTEM SET work_mem = '4MB';
```

### Docker Resource Limits
```yaml
# In docker-compose.yml
services:
  api-service:
    deploy:
      resources:
        limits:
          memory: 512M
          cpus: '0.5'
        reservations:
          memory: 256M
          cpus: '0.25'
```

### Temporal Worker Configuration
```go
// Optimize worker performance
workerOptions := worker.Options{
    MaxConcurrentActivityExecutionSize: 10,
    MaxConcurrentWorkflowTaskExecutionSize: 10,
    TaskQueueActivitiesPerSecond: 100,
}
```

## Security Configuration

### Environment Security
```bash
# Use environment files for secrets
echo "DB_PASSWORD=secure_password" > .env.local

# Set proper file permissions
chmod 600 .env.local
```

### Network Security
```yaml
# Restrict external access
services:
  postgres:
    # Remove external port exposure
    # ports:
    #   - "5432:5432"
    expose:
      - "5432"
```

### Production Security Checklist
- [ ] Change default passwords
- [ ] Enable TLS/HTTPS
- [ ] Implement authentication
- [ ] Configure firewall rules
- [ ] Set up secrets management
- [ ] Enable audit logging
- [ ] Configure backup strategy

## Monitoring Setup

### Basic Monitoring
```bash
# System metrics
docker stats --format "table {{.Container}}\t{{.CPUPerc}}\t{{.MemUsage}}"

# Application metrics
curl http://localhost:8000/metrics
```

### Advanced Monitoring
- Prometheus for metrics collection
- Grafana for visualization
- ELK stack for log analysis
- Temporal metrics dashboard

## Backup and Recovery

### Database Backup
```bash
# Create backup
docker exec temporal-poc-postgres-1 pg_dump -U postgres orders_db > backup.sql

# Restore backup
docker exec -i temporal-poc-postgres-1 psql -U postgres orders_db < backup.sql
```

### Configuration Backup
```bash
# Backup Docker volumes
docker run --rm -v temporal-poc_postgres_data:/data -v $(pwd):/backup alpine tar czf /backup/postgres_backup.tar.gz /data
```

This setup guide provides comprehensive instructions for getting the Temporal POC running in various environments with proper troubleshooting and optimization guidance.