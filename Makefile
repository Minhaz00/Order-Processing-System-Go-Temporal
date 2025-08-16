.PHONY: build up down clean logs test-order test-inventory help

# Default target
help:
	@echo "Available commands:"
	@echo "  build        - Build Docker images"
	@echo "  up           - Start all services"
	@echo "  down         - Stop all services"
	@echo "  clean        - Stop services and remove volumes"
	@echo "  logs         - View logs from all services"
	@echo "  logs-api     - View API service logs"
	@echo "  logs-worker  - View worker service logs"
	@echo "  test-order   - Create a test order"
	@echo "  test-inventory - Check inventory"
	@echo "  status       - Check service status"

# Build Docker images
build:
	docker-compose build

# Start all services
up:
	docker-compose up -d
	@echo "Services starting..."
	@echo "API: http://localhost:8000"
	@echo "Temporal UI: http://localhost:8080"
	@echo "PostgreSQL: localhost:5432"

# Stop all services
down:
	docker-compose down

# Clean up everything including volumes
clean:
	docker-compose down -v
	docker system prune -f

# View logs
logs:
	docker-compose logs -f

logs-api:
	docker-compose logs -f api-service

logs-worker:
	docker-compose logs -f worker

logs-temporal:
	docker-compose logs -f temporal

# Check service status
status:
	docker-compose ps

# Wait for services to be ready
wait:
	@echo "Waiting for services to be ready..."
	@timeout /t 15 /nobreak > nul 2>&1 || sleep 15 2>/dev/null || ping 127.0.0.1 -n 16 > nul
	@curl -f http://localhost:8000/health 2>/dev/null || (echo "API not ready, waiting longer..." && timeout /t 10 /nobreak > nul 2>&1 || sleep 10 2>/dev/null || ping 127.0.0.1 -n 11 > nul)
	@curl -f http://localhost:8000/health 2>/dev/null || (echo "API still not ready, please check logs" && exit 1)
	@echo "Services are ready!"

# Test endpoints
test-order:
	@echo "Creating test order..."
	curl -X POST http://localhost:8000/api/v1/orders \
		-H "Content-Type: application/json" \
		-d '{"user_id": "user123", "product_id": "PROD001", "quantity": 2}' \
		| jq '.'

test-inventory:
	@echo "Checking inventory for PROD001..."
	curl -s http://localhost:8000/api/v1/inventory/PROD001 | jq '.'

test-all-orders:
	@echo "Getting all orders..."
	curl -s http://localhost:8000/api/v1/orders | jq '.'

# Development workflow
dev: clean build up wait test-inventory test-order
	@echo "Development environment is ready!"
	@echo "Check Temporal UI at http://localhost:8080"

# Production-like deployment
deploy: build up
	@echo "Production deployment completed"