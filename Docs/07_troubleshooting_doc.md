# Troubleshooting Guide

## Common Issues and Solutions

### Docker Compose Issues

#### Services Won't Start

**Problem**: `docker-compose up` fails or services crash immediately

**Solutions**:
```bash
# Check what's wrong
docker-compose logs

# Check specific service
docker-compose logs postgres
docker-compose logs temporal
docker-compose logs api-service

# Check if ports are already in use
netstat -tulpn | grep :8000
netstat -tulpn | grep :7233
netstat -tulpn | grep :5432

# Kill processes using ports
sudo kill -9 $(lsof -ti:8000)

# Clean up and restart
docker-compose down -v
docker-compose up -d
```

#### Port Conflicts

**Problem**: `Port 8000 is already in use`

**Solutions**:
```bash
# Find what's using the port
lsof -i :8000

# Kill the process
sudo kill -9 <PID>

# Or change port in docker-compose.yml
ports:
  - "8001:8000"  # Use 8001 instead
```

#### Out of Disk Space

**Problem**: `No space left on device`

**Solutions**:
```bash
# Check disk usage
df -h

# Clean up Docker
docker system prune -a
docker volume prune

# Remove unused containers
docker container prune

# Remove unused images
docker image prune -a
```

### Database Issues

#### Connection Refused

**Problem**: `Connection refused` to PostgreSQL

**Diagnostic Steps**:
```bash
# Check if PostgreSQL container is running
docker-compose ps postgres

# Check PostgreSQL logs
docker-compose logs postgres

# Try connecting manually
docker exec -it temporal-poc_postgres_1 psql -U postgres -d orders_db

# Check if database is initialized
docker exec temporal-poc_postgres_1 psql -U postgres -c "\l"
```

**Solutions**:
```bash
# Restart PostgreSQL
docker-compose restart postgres

# If data is corrupted, reset database
docker-compose down
docker volume rm temporal-poc_postgres_data
docker-compose up -d
```

#### Database Lock Issues

**Problem**: `Database is locked` or `Deadlock detected`

**Solutions**:
```bash
# Check active connections
docker exec temporal-poc_postgres_1 psql -U postgres -d orders_db -c "
SELECT pid, now() - pg_stat_activity.query_start AS duration, query 
FROM pg_stat_activity 
WHERE (now() - pg_stat_activity.query_start) > interval '5 minutes';"

# Kill long-running queries
docker exec temporal-poc_postgres_1 psql -U postgres -d orders_db -c "
SELECT pg_terminate_backend(pid) 
FROM pg_stat_activity 
WHERE (now() - pg_stat_activity.query_start) > interval '5 minutes';"

# Restart if necessary
docker-compose restart postgres
```

### Temporal Issues

#### Temporal Server Not Starting

**Problem**: Temporal server fails to start or connect

**Diagnostic Steps**:
```bash
# Check Temporal logs
docker-compose logs temporal

# Common error patterns to look for:
# - "Unsupported driver specified"
# - "failed to connect to database"
# - "port already in use"
```

**Solutions**:
```bash
# Fix driver name (common issue)
# In docker-compose.yml, ensure:
environment:
  - DB=postgres12  # NOT just "postgres"

# Check database connection
docker exec temporal-poc_postgres_1 psql -U postgres -l

# Restart Temporal
docker-compose restart temporal

# Wait for Temporal to be ready
timeout 60 bash -c 'until curl -f http://localhost:7233; do sleep 1; done'
```

#### Workflow Execution Issues

**Problem**: Workflows not executing or stuck

**Diagnostic Steps**:
```bash
# Check worker logs
docker-compose logs worker

# Check Temporal UI
open http://localhost:8080

# Check task queue
# In Temporal UI: Go to "Task Queues" -> "order-processing"
```

**Solutions**:
```bash
# Restart worker
docker-compose restart worker

# Check if worker is registered properly
# Look for "Worker started" in logs
docker-compose logs worker | grep "Worker"

# Verify task queue name matches
# In workflows: TaskQueue: "order-processing"
# In worker: TaskQueue: "order-processing"
```

### API Service Issues

#### API Not Responding

**Problem**: `curl http://localhost:8000/health` fails

**Diagnostic Steps**:
```bash
# Check if API container is running
docker-compose ps api-service

# Check API logs
docker-compose logs api-service

# Check if port is accessible
telnet localhost 8000
```

**Solutions**:
```bash
# Restart API service
docker-compose restart api-service

# Check environment variables
docker exec temporal-poc_api-service_1 env | grep DB_

# Rebuild if code changed
docker-compose build api-service
docker-compose up -d api-service
```

#### 500 Internal Server Error

**Problem**: API returns 500 errors

**Diagnostic Steps**:
```bash
# Check API logs for stack traces
docker-compose logs api-service | tail -50

# Test database connection from API
docker exec temporal-poc_api-service_1 /bin/sh
# Inside container: try connecting to database
```

**Common Causes & Solutions**:

1. **Database Connection Issue**:
```bash
# Check DB environment variables
docker-compose logs api-service | grep "database"

# Verify database is accessible
docker exec temporal-poc_api-service_1 ping postgres
```

2. **Temporal Connection Issue**:
```bash
# Check if Temporal is reachable
docker exec temporal-poc_api-service_1 ping temporal

# Check Temporal server status
curl http://localhost:7233
```

### Application Logic Issues

#### Payment Failures

**Problem**: All payments failing

**Check**: Payment simulation logic in `activities.go`
```go
// Check this line in ProcessPayment activity:
if rand.Float32() < 0.1 {  // 10% failure rate
    // This causes payment to fail
}
```

**Solution**: This is intentional for testing. To reduce failures:
```go
if rand.Float32() < 0.01 {  // 1% failure rate
```

#### Inventory Not Updating

**Problem**: Inventory quantity not decreasing after orders

**Diagnostic Steps**:
```bash
# Check current inventory
curl http://localhost:8000/api/v1/inventory/PROD001

# Check orders table
docker exec temporal-poc_postgres_1 psql -U postgres -d orders_db -c "
SELECT order_id, product_id, quantity, status FROM orders ORDER BY created_at DESC LIMIT 5;"

# Check workflow logs
docker-compose logs worker | grep "inventory"
```

**Solutions**:
```bash
# Check if inventory reservation activity is working
docker-compose logs worker | grep "ValidateAndReserveInventory"

# Manually check inventory in database
docker exec temporal-poc_postgres_1 psql -U postgres -d orders_db -c "
SELECT * FROM inventory;"
```

### Performance Issues

#### Slow Response Times

**Problem**: API responses taking too long

**Diagnostic Steps**:
```bash
# Check resource usage
docker stats

# Check database query performance
docker exec temporal-poc_postgres_1 psql -U postgres -d orders_db -c "
SELECT query, mean_time, calls 
FROM pg_stat_statements 
ORDER BY mean_time DESC LIMIT 10;"

# Check for blocking queries
docker exec temporal-poc_postgres_1 psql -U postgres -d orders_db -c "
SELECT blocked_locks.pid AS blocked_pid,
       blocking_locks.pid AS blocking_pid,
       blocked_activity.query AS blocked_statement
FROM pg_catalog.pg_locks blocked_locks
JOIN pg_catalog.pg_stat_activity blocked_activity ON blocked_activity.pid = blocked_locks.pid
JOIN pg_catalog.pg_locks blocking_locks ON blocking_locks.locktype = blocked_locks.locktype
WHERE NOT blocked_locks.granted;"
```

**Solutions**:
```bash
# Add database indexes if needed
docker exec temporal-poc_postgres_1 psql -U postgres -d orders_db -c "
CREATE INDEX CONCURRENTLY idx_orders_status ON orders(status);
CREATE INDEX CONCURRENTLY idx_orders_created_at ON orders(created_at);"

# Increase database connection pool
# In database.go, modify connection settings:
db.SetMaxOpenConns(25)
db.SetMaxIdleConns(5)
```

#### High Memory Usage

**Problem**: Containers using too much memory

**Solutions**:
```bash
# Limit container memory in docker-compose.yml:
services:
  api-service:
    deploy:
      resources:
        limits:
          memory: 512M
        reservations:
          memory: 256M
```

### Network Issues

#### Services Can't Communicate

**Problem**: API can't connect to database or Temporal

**Diagnostic Steps**:
```bash
# Check Docker networks
docker network ls
docker network inspect temporal-poc_default

# Test connectivity between containers
docker exec temporal-poc_api-service_1 ping postgres
docker exec temporal-poc_api-service_1 ping temporal

# Check DNS resolution
docker exec temporal-poc_api-service_1 nslookup postgres
```

**Solutions**:
```bash
# Restart Docker network
docker-compose down
docker-compose up -d

# Explicitly define network in docker-compose.yml:
networks:
  temporal-network:
    driver: bridge

services:
  postgres:
    networks:
      - temporal-network
```

## Environment-Specific Issues

### Windows Issues

#### Line Ending Problems
```bash
# Convert line endings if scripts fail
dos2unix setup.sh
dos2unix *.sh
```

#### Path Issues
```bash
# Use absolute paths in Windows
docker-compose up -d --build
```

### macOS Issues

#### Port Binding on M1 Macs
```bash
# If PostgreSQL port conflicts with local installation
ports:
  - "5433:5432"  # Use different external port
```

### Linux Issues

#### Permission Denied
```bash
# Fix Docker permissions
sudo usermod -aG docker $USER
newgrp docker

# Fix file permissions
sudo chown -R $USER:$USER .
```

## Debugging Workflow

### Step-by-Step Debugging

1. **Check Service Status**:
```bash
docker-compose ps
```

2. **Check Logs**:
```bash
# Start with overview
docker-compose logs --tail=50

# Then specific services
docker-compose logs api-service
docker-compose logs worker
docker-compose logs postgres
docker-compose logs temporal
```

3. **Test Connectivity**:
```bash
# API health
curl http://localhost:8000/health

# Database connection
docker exec temporal-poc_postgres_1 pg_isready -U postgres

# Temporal UI
curl http://localhost:8080
```

4. **Check Resources**:
```bash
docker stats
df -h
free -h
```

5. **Test API Endpoints**:
```bash
# Check inventory
curl http://localhost:8000/api/v1/inventory/PROD001

# Create test order
curl -X POST http://localhost:8000/api/v1/orders \
  -H "Content-Type: application/json" \
  -d '{"user_id": "debug_user", "product_id": "PROD001", "quantity": 1}'
```

## Getting Help

### Collect Debug Information

```bash
#!/bin/bash
# debug-info.sh - Collect system information for troubleshooting

echo "=== System Information ===="
uname -a
docker --version
docker-compose --version

echo "=== Container Status ===="
docker-compose ps

echo "=== Resource Usage ===="
docker stats --no-stream

echo "=== Recent Logs ===="
docker-compose logs --tail=20

echo "=== Network Info ===="
docker network ls

echo "=== Volume Info ===="
docker volume ls

echo "=== Port Usage ===="
netstat -tulpn | grep -E ':(8000|7233|5432|8080)'
```

Run this script and share the output when asking for help.

### Log Analysis

```bash
# Save all logs to file for analysis
docker-compose logs > debug-logs.txt

# Filter for errors
docker-compose logs | grep -i error

# Filter for specific service
docker-compose logs worker | grep -i "payment\|inventory"
```

This troubleshooting guide covers the most common issues you'll encounter. Most problems can be solved by checking logs and restarting services!