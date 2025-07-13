# ProperMCP Integration Examples Makefile

.PHONY: help setup start stop clean test test-integration benchmark deps logs status

# Default target
help: ## Show this help message
	@echo "ProperMCP Integration Examples"
	@echo "=============================="
	@echo ""
	@echo "Available targets:"
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Setup and dependency management
setup: ## Setup the integration environment
	@echo "🚀 Setting up ProperMCP integration environment..."
	@docker --version >/dev/null 2>&1 || (echo "❌ Docker is required but not installed" && exit 1)
	@docker-compose --version >/dev/null 2>&1 || (echo "❌ Docker Compose is required but not installed" && exit 1)
	@go version >/dev/null 2>&1 || (echo "❌ Go is required but not installed" && exit 1)
	@echo "✅ Prerequisites check passed"
	@$(MAKE) deps
	@$(MAKE) start-deps
	@echo "🎉 Setup complete!"

deps: ## Install Go dependencies for all examples
	@echo "📦 Installing Go dependencies..."
	@cd redis-cache && go mod tidy
	@cd microservices && go mod tidy
	@cd event-sourcing && go mod tidy
	@echo "✅ Dependencies installed"

# Docker services management
start-deps: ## Start all dependency services (Redis, PostgreSQL, Kafka, etc.)
	@echo "🐳 Starting dependency services..."
	@docker-compose up -d redis postgres mongodb kafka rabbitmq elasticsearch prometheus grafana jaeger minio consul vault nats adminer
	@echo "⏳ Waiting for services to be ready..."
	@sleep 10
	@$(MAKE) wait-for-services
	@echo "✅ All services are ready"

start: start-deps ## Start all services including examples
	@echo "🚀 Starting ProperMCP integration examples..."
	@$(MAKE) start-redis-cache &
	@$(MAKE) start-microservices &
	@$(MAKE) start-event-sourcing &
	@echo "✅ All examples started"

stop: ## Stop all services
	@echo "🛑 Stopping all services..."
	@docker-compose down
	@pkill -f "go run.*main.go" || true
	@echo "✅ All services stopped"

clean: stop ## Clean up all containers and volumes
	@echo "🧹 Cleaning up..."
	@docker-compose down -v --remove-orphans
	@docker system prune -f
	@echo "✅ Cleanup complete"

# Individual example management
start-redis-cache: ## Start Redis cache integration example
	@echo "🔴 Starting Redis cache integration..."
	@cd redis-cache && go run main.go &
	@echo "✅ Redis cache integration started on :8080"

start-microservices: ## Start microservices integration example
	@echo "🔗 Starting microservices integration..."
	@cd microservices && go run main.go &
	@echo "✅ Microservices integration started on :8081"

start-event-sourcing: ## Start event sourcing integration example
	@echo "📚 Starting event sourcing integration..."
	@cd event-sourcing && go run main.go &
	@echo "✅ Event sourcing integration started on :8082"

# Testing
test: ## Run unit tests for all examples
	@echo "🧪 Running unit tests..."
	@cd redis-cache && go test -v ./...
	@cd microservices && go test -v ./...
	@cd event-sourcing && go test -v ./...
	@echo "✅ Unit tests completed"

test-integration: ## Run integration tests
	@echo "🔬 Running integration tests..."
	@$(MAKE) start-deps
	@sleep 5
	@go test -v -tags=integration ./...
	@echo "✅ Integration tests completed"

benchmark: ## Run benchmark tests
	@echo "⚡ Running benchmark tests..."
	@$(MAKE) start-deps
	@sleep 5
	@go test -bench=. -benchmem ./...
	@echo "✅ Benchmark tests completed"

# Monitoring and debugging
logs: ## Show logs from all services
	@docker-compose logs -f

logs-redis: ## Show Redis logs
	@docker-compose logs -f redis

logs-postgres: ## Show PostgreSQL logs
	@docker-compose logs -f postgres

logs-kafka: ## Show Kafka logs
	@docker-compose logs -f kafka

status: ## Show status of all services
	@echo "📊 Service Status:"
	@echo "=================="
	@docker-compose ps
	@echo ""
	@echo "🔍 Health Checks:"
	@echo "=================="
	@$(MAKE) health-check

health-check: ## Check health of all services
	@echo "Redis:        $$(curl -s -o /dev/null -w '%{http_code}' http://localhost:6379 2>/dev/null || echo 'DOWN')"
	@echo "PostgreSQL:   $$(docker-compose exec -T postgres pg_isready -U testuser 2>/dev/null && echo 'UP' || echo 'DOWN')"
	@echo "Kafka:        $$(docker-compose exec -T kafka kafka-broker-api-versions --bootstrap-server localhost:9092 >/dev/null 2>&1 && echo 'UP' || echo 'DOWN')"
	@echo "Prometheus:   $$(curl -s -o /dev/null -w '%{http_code}' http://localhost:9090/-/healthy 2>/dev/null)"
	@echo "Grafana:      $$(curl -s -o /dev/null -w '%{http_code}' http://localhost:3000/api/health 2>/dev/null)"
	@echo "Jaeger:       $$(curl -s -o /dev/null -w '%{http_code}' http://localhost:16686 2>/dev/null)"

wait-for-services: ## Wait for all services to be ready
	@echo "⏳ Waiting for Redis..."
	@timeout 60 bash -c 'until docker-compose exec -T redis redis-cli ping >/dev/null 2>&1; do sleep 1; done'
	@echo "⏳ Waiting for PostgreSQL..."
	@timeout 60 bash -c 'until docker-compose exec -T postgres pg_isready -U testuser >/dev/null 2>&1; do sleep 1; done'
	@echo "⏳ Waiting for Kafka..."
	@timeout 60 bash -c 'until docker-compose exec -T kafka kafka-broker-api-versions --bootstrap-server localhost:9092 >/dev/null 2>&1; do sleep 1; done'

# Development helpers
dev-redis: ## Start only Redis for development
	@docker-compose up -d redis
	@echo "🔴 Redis started on localhost:6379"

dev-postgres: ## Start only PostgreSQL for development
	@docker-compose up -d postgres
	@echo "🐘 PostgreSQL started on localhost:5432"

dev-kafka: ## Start only Kafka (with Zookeeper) for development
	@docker-compose up -d zookeeper kafka
	@echo "📨 Kafka started on localhost:9092"

dev-monitoring: ## Start monitoring stack (Prometheus, Grafana, Jaeger)
	@docker-compose up -d prometheus grafana jaeger
	@echo "📊 Monitoring stack started:"
	@echo "  - Prometheus: http://localhost:9090"
	@echo "  - Grafana:    http://localhost:3000 (admin/admin)"
	@echo "  - Jaeger:     http://localhost:16686"

# Example usage demonstrations
demo-redis: ## Run Redis cache demo
	@echo "🔴 Redis Cache Demo"
	@echo "==================="
	@echo "Setting a key..."
	@curl -s -X POST http://localhost:8080/mcp/tools/invoke \
		-H "Content-Type: application/json" \
		-d '{"tool_name":"redis_cache","operation_name":"set","arguments":{"key":"demo:user","value":"{\"name\":\"Demo User\",\"email\":\"demo@example.com\"}","ttl":300}}' | jq .
	@echo ""
	@echo "Getting the key..."
	@curl -s -X POST http://localhost:8080/mcp/tools/invoke \
		-H "Content-Type: application/json" \
		-d '{"tool_name":"redis_cache","operation_name":"get","arguments":{"key":"demo:user"}}' | jq .

demo-microservices: ## Run microservices demo
	@echo "🔗 Microservices Demo"
	@echo "====================="
	@echo "Discovering services..."
	@curl -s -X POST http://localhost:8081/mcp/tools/invoke \
		-H "Content-Type: application/json" \
		-d '{"tool_name":"microservice","operation_name":"discover_services","arguments":{}}' | jq .

demo-events: ## Run event sourcing demo
	@echo "📚 Event Sourcing Demo"
	@echo "======================"
	@echo "Creating a user event..."
	@curl -s -X POST http://localhost:8082/mcp/tools/invoke \
		-H "Content-Type: application/json" \
		-d '{"tool_name":"event_sourcing","operation_name":"save_event","arguments":{"event_type":"user_created","aggregate_id":"demo-user","data":"{\"name\":\"Demo User\",\"email\":\"demo@example.com\"}"}}' | jq .
	@echo ""
	@echo "Getting user projection..."
	@curl -s -X POST http://localhost:8082/mcp/tools/invoke \
		-H "Content-Type: application/json" \
		-d '{"tool_name":"event_sourcing","operation_name":"get_projection","arguments":{"projection_name":"user_projection","entity_id":"demo-user"}}' | jq .

# Documentation and help
docs: ## Open documentation in browser
	@echo "📚 Opening documentation..."
	@open http://localhost:3000 2>/dev/null || xdg-open http://localhost:3000 2>/dev/null || echo "Please open http://localhost:3000 in your browser"

urls: ## Show all service URLs
	@echo "🔗 Service URLs:"
	@echo "================"
	@echo "Redis Cache Example:    http://localhost:8080"
	@echo "Microservices Example:  http://localhost:8081"
	@echo "Event Sourcing Example: http://localhost:8082"
	@echo ""
	@echo "Infrastructure:"
	@echo "Redis:                  localhost:6379"
	@echo "PostgreSQL:             localhost:5432"
	@echo "MongoDB:                localhost:27017"
	@echo "Kafka:                  localhost:9092"
	@echo "RabbitMQ:               localhost:5672"
	@echo "RabbitMQ Management:    http://localhost:15672"
	@echo ""
	@echo "Monitoring:"
	@echo "Prometheus:             http://localhost:9090"
	@echo "Grafana:                http://localhost:3000"
	@echo "Jaeger:                 http://localhost:16686"
	@echo "Adminer:                http://localhost:8080"

# Quick start for different scenarios
quick-start: ## Quick start with all services
	@echo "🚀 ProperMCP Integration Quick Start"
	@echo "===================================="
	@$(MAKE) setup
	@$(MAKE) start
	@echo ""
	@echo "🎉 All services are running!"
	@$(MAKE) urls

quick-cache: ## Quick start for cache integration only
	@$(MAKE) dev-redis
	@$(MAKE) start-redis-cache
	@echo "🔴 Redis cache integration ready!"

quick-microservices: ## Quick start for microservices integration only
	@$(MAKE) start-microservices
	@echo "🔗 Microservices integration ready!"

quick-events: ## Quick start for event sourcing integration only
	@$(MAKE) start-event-sourcing
	@echo "📚 Event sourcing integration ready!"

# Maintenance
update: ## Update all Docker images
	@echo "🔄 Updating Docker images..."
	@docker-compose pull
	@echo "✅ Images updated"

backup: ## Backup all data volumes
	@echo "💾 Creating backup..."
	@mkdir -p backups
	@docker run --rm -v propermcp_redis_data:/data -v $(PWD)/backups:/backup alpine tar czf /backup/redis_$(shell date +%Y%m%d_%H%M%S).tar.gz -C /data .
	@docker run --rm -v propermcp_postgres_data:/data -v $(PWD)/backups:/backup alpine tar czf /backup/postgres_$(shell date +%Y%m%d_%H%M%S).tar.gz -C /data .
	@echo "✅ Backup complete"

# Default environment variables
export REDIS_ADDR ?= localhost:6379
export POSTGRES_HOST ?= localhost
export POSTGRES_PORT ?= 5432
export POSTGRES_DB ?= testdb
export POSTGRES_USER ?= testuser
export POSTGRES_PASSWORD ?= testpass
export KAFKA_BROKERS ?= localhost:9092
