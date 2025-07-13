# ProperMCP Integration Examples

This directory contains practical examples of integrating ProperMCP with various systems, services, and architectural patterns.

## 📁 Directory Structure

```
integration/
├── redis-cache/           # Redis caching and pub/sub integration
├── microservices/         # Microservice communication patterns
├── event-sourcing/        # Event sourcing and CQRS implementation
├── database-pool/         # Database connection pooling
├── message-queue/         # Message queue integration (Kafka, RabbitMQ)
├── auth-jwt/             # JWT authentication integration
├── monitoring/           # Observability and monitoring
├── service-mesh/         # Service mesh integration (Istio, Linkerd)
├── cloud-aws/            # AWS services integration
├── cloud-gcp/            # Google Cloud Platform integration
└── README.md             # This file
```

## 🔴 Redis Cache Integration

**Location**: `redis-cache/`

Demonstrates Redis integration for caching and pub/sub messaging.

### Features
- Key-value caching with TTL support
- Pub/sub messaging
- Connection pooling
- Health monitoring

### Usage
```bash
cd redis-cache
go run main.go

# Test caching
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "redis_cache",
    "operation_name": "set",
    "arguments": {
      "key": "user:123",
      "value": "{\"name\":\"John\",\"email\":\"john@example.com\"}",
      "ttl": 3600
    }
  }'
```

### Prerequisites
- Redis server running on localhost:6379
- Go Redis client: `go get github.com/redis/go-redis/v9`

## 🔗 Microservices Integration

**Location**: `microservices/`

Shows how to integrate ProperMCP in a microservices architecture with service discovery.

### Features
- Service discovery and registration
- Inter-service communication
- Health checks
- Retry logic with exponential backoff
- Circuit breaker pattern

### Usage
```bash
cd microservices
go run main.go

# Call another service
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "microservice",
    "operation_name": "call_service",
    "arguments": {
      "service_name": "user-service",
      "endpoint": "/api/users/123",
      "method": "GET"
    }
  }'
```

### Architecture
```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   ProperMCP     │    │  Service        │    │  Target         │
│   Gateway       │───▶│  Discovery      │───▶│  Service        │
│                 │    │                 │    │                 │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## 📚 Event Sourcing Integration

**Location**: `event-sourcing/`

Implements event sourcing and CQRS patterns with ProperMCP.

### Features
- Event store implementation
- Event projections
- Aggregate reconstruction
- CQRS read models
- Event replay capabilities

### Usage
```bash
cd event-sourcing
go run main.go

# Save an event
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "event_sourcing",
    "operation_name": "save_event",
    "arguments": {
      "event_type": "user_created",
      "aggregate_id": "user-123",
      "data": "{\"name\":\"John Doe\",\"email\":\"john@example.com\"}"
    }
  }'
```

### Event Flow
```
Command ──▶ Event ──▶ Event Store ──▶ Projections ──▶ Read Models
                           │
                           ▼
                    Event Handlers
```

## 🗄️ Database Pool Integration

**Location**: `database-pool/`

Demonstrates database connection pooling and transaction management.

### Features
- Connection pooling
- Transaction management
- Query optimization
- Health monitoring
- Multiple database support

### Supported Databases
- PostgreSQL
- MySQL
- SQLite
- MongoDB

## 📨 Message Queue Integration

**Location**: `message-queue/`

Shows integration with various message queue systems.

### Supported Systems
- Apache Kafka
- RabbitMQ
- AWS SQS
- Google Cloud Pub/Sub
- Azure Service Bus

### Features
- Producer/Consumer patterns
- Dead letter queues
- Message routing
- Batch processing

## 🔐 JWT Authentication Integration

**Location**: `auth-jwt/`

Implements JWT-based authentication and authorization.

### Features
- JWT token generation and validation
- Role-based access control (RBAC)
- Token refresh mechanisms
- Middleware integration

### Usage
```bash
cd auth-jwt
go run main.go

# Generate token
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "auth",
    "operation_name": "generate_token",
    "arguments": {
      "user_id": "123",
      "roles": ["user", "admin"]
    }
  }'
```

## 📊 Monitoring Integration

**Location**: `monitoring/`

Comprehensive observability and monitoring setup.

### Features
- Prometheus metrics
- Distributed tracing
- Structured logging
- Health checks
- Performance monitoring

### Metrics Collected
- Request/response times
- Error rates
- Throughput
- Resource utilization
- Custom business metrics

## 🕸️ Service Mesh Integration

**Location**: `service-mesh/`

Integration with service mesh technologies.

### Supported Meshes
- Istio
- Linkerd
- Consul Connect

### Features
- Traffic management
- Security policies
- Observability
- Circuit breaking
- Load balancing

## ☁️ Cloud Platform Integration

### AWS Integration (`cloud-aws/`)

**Services Supported:**
- S3 (Object Storage)
- DynamoDB (NoSQL Database)
- Lambda (Serverless Functions)
- SQS (Message Queue)
- SNS (Notifications)

### GCP Integration (`cloud-gcp/`)

**Services Supported:**
- Cloud Storage
- Firestore
- Cloud Functions
- Pub/Sub
- BigQuery

### Azure Integration (`cloud-azure/`)

**Services Supported:**
- Blob Storage
- Cosmos DB
- Azure Functions
- Service Bus
- Event Hubs

## 🚀 Getting Started

### Prerequisites

1. **Go 1.21+**
2. **Docker** (for running dependencies)
3. **ProperMCP Framework**

### Quick Setup

1. **Clone the repository:**
   ```bash
   git clone https://github.com/wongpinter/propermcp.git
   cd propermcp/examples/integration
   ```

2. **Start dependencies with Docker Compose:**
   ```bash
   docker-compose up -d redis postgres kafka
   ```

3. **Run an integration example:**
   ```bash
   cd redis-cache
   go mod tidy
   go run main.go
   ```

4. **Test the integration:**
   ```bash
   curl -X GET http://localhost:8080/mcp/status
   ```

### Docker Compose Services

The provided `docker-compose.yml` includes:

```yaml
services:
  redis:
    image: redis:7-alpine
    ports: ["6379:6379"]
  
  postgres:
    image: postgres:15-alpine
    ports: ["5432:5432"]
    environment:
      POSTGRES_DB: testdb
      POSTGRES_USER: testuser
      POSTGRES_PASSWORD: testpass
  
  kafka:
    image: confluentinc/cp-kafka:latest
    ports: ["9092:9092"]
  
  mongodb:
    image: mongo:6
    ports: ["27017:27017"]
```

## 🔧 Configuration

### Environment Variables

Each integration example supports configuration via environment variables:

```bash
# Redis Configuration
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_NAME=testdb
DB_USER=testuser
DB_PASSWORD=testpass

# Kafka Configuration
KAFKA_BROKERS=localhost:9092
KAFKA_TOPIC=events

# Service Configuration
SERVICE_NAME=propermcp-integration
SERVICE_VERSION=1.0.0
SERVICE_PORT=8080
```

### Configuration Files

Some examples support YAML configuration:

```yaml
# config.yaml
server:
  host: "0.0.0.0"
  port: 8080
  
redis:
  addr: "localhost:6379"
  password: ""
  db: 0
  pool_size: 10

database:
  driver: "postgres"
  host: "localhost"
  port: 5432
  name: "testdb"
  user: "testuser"
  password: "testpass"
```

## 🧪 Testing

### Unit Tests

Each integration includes comprehensive unit tests:

```bash
cd redis-cache
go test -v ./...
```

### Integration Tests

Run integration tests with real dependencies:

```bash
# Start dependencies
docker-compose up -d

# Run integration tests
go test -tags=integration -v ./...
```

### Load Testing

Performance testing with various tools:

```bash
# Using Apache Bench
ab -n 1000 -c 10 http://localhost:8080/mcp/status

# Using wrk
wrk -t12 -c400 -d30s http://localhost:8080/mcp/status
```

## 📚 Best Practices

### 1. Connection Management
- Use connection pooling for databases
- Implement proper connection lifecycle management
- Monitor connection health

### 2. Error Handling
- Implement circuit breaker patterns
- Use exponential backoff for retries
- Provide meaningful error messages

### 3. Security
- Validate all inputs
- Use secure communication (TLS)
- Implement proper authentication/authorization

### 4. Monitoring
- Collect comprehensive metrics
- Implement distributed tracing
- Use structured logging

### 5. Performance
- Implement caching strategies
- Use async processing where appropriate
- Optimize database queries

## 🔗 Related Documentation

- [ProperMCP Integration Guide](../../docs/INTEGRATION.md)
- [API Documentation](../../docs/API.md)
- [Deployment Guide](../../docs/DEPLOYMENT.md)
- [Architecture Overview](../../docs/ARCHITECTURE.md)

## 🆘 Troubleshooting

### Common Issues

1. **Connection Refused**
   - Ensure dependencies are running
   - Check firewall settings
   - Verify connection strings

2. **Authentication Errors**
   - Check credentials
   - Verify token expiration
   - Ensure proper permissions

3. **Performance Issues**
   - Monitor resource usage
   - Check connection pool settings
   - Analyze query performance

### Getting Help

- [GitHub Issues](https://github.com/wongpinter/propermcp/issues)
- [Discussions](https://github.com/wongpinter/propermcp/discussions)
- [Documentation](../../docs/)

Happy integrating! 🚀
