# ProperMCP Deployment Examples

This directory contains comprehensive deployment examples for ProperMCP in various environments.

## 📁 Directory Structure

```
deployment/
├── docker/                 # Docker deployment
│   ├── Dockerfile          # Multi-stage production Dockerfile
│   ├── docker-compose.yml  # Complete stack with monitoring
│   └── nginx/              # Nginx configuration
├── kubernetes/             # Kubernetes deployment
│   ├── namespace.yaml      # Namespace and RBAC
│   ├── postgres.yaml       # PostgreSQL database
│   ├── redis.yaml          # Redis cache
│   ├── app.yaml            # Main application
│   ├── ingress.yaml        # Ingress and networking
│   └── hpa.yaml            # Auto-scaling and monitoring
├── standalone/             # Standalone deployment
│   ├── systemd/            # Systemd service files
│   └── install.sh          # Installation script
└── README.md               # This file
```

## 🐳 Docker Deployment

### Quick Start

```bash
# Clone the repository
git clone https://github.com/wongpinter/propermcp.git
cd propermcp/examples/deployment/docker

# Build and start the stack
docker-compose up -d

# Check status
docker-compose ps

# View logs
docker-compose logs -f mcp-server
```

### Features

- **Multi-stage build** for optimized image size
- **Complete stack** with PostgreSQL, Redis, Nginx
- **Monitoring** with Prometheus and Grafana
- **Log aggregation** with Loki
- **Health checks** and auto-restart
- **Resource limits** and security settings

### Configuration

Edit `docker-compose.yml` to customize:

```yaml
environment:
  - MCP_LOG_LEVEL=debug
  - RATE_LIMIT_RPS=200
  - JWT_SECRET=your-production-secret
```

### Accessing Services

- **ProperMCP API**: http://localhost:8080
- **Grafana Dashboard**: http://localhost:3000 (admin/admin)
- **Prometheus**: http://localhost:9091
- **Nginx**: http://localhost:80

## ☸️ Kubernetes Deployment

### Prerequisites

- Kubernetes cluster (1.20+)
- kubectl configured
- Ingress controller (nginx recommended)
- cert-manager (for TLS certificates)
- Prometheus operator (for monitoring)

### Quick Start

```bash
# Apply all manifests
kubectl apply -f kubernetes/

# Check deployment status
kubectl get pods -n propermcp

# Get service URL
kubectl get ingress -n propermcp
```

### Step-by-Step Deployment

1. **Create namespace and RBAC**:
   ```bash
   kubectl apply -f kubernetes/namespace.yaml
   ```

2. **Deploy PostgreSQL**:
   ```bash
   kubectl apply -f kubernetes/postgres.yaml
   ```

3. **Deploy Redis**:
   ```bash
   kubectl apply -f kubernetes/redis.yaml
   ```

4. **Deploy application**:
   ```bash
   kubectl apply -f kubernetes/app.yaml
   ```

5. **Configure ingress and networking**:
   ```bash
   kubectl apply -f kubernetes/ingress.yaml
   ```

6. **Set up auto-scaling and monitoring**:
   ```bash
   kubectl apply -f kubernetes/hpa.yaml
   ```

### Configuration

Update secrets in `namespace.yaml`:

```bash
# Encode your values
echo -n "your-database-password" | base64
echo -n "your-jwt-secret" | base64

# Update the secret in namespace.yaml
```

### Features

- **High availability** with 3 replicas
- **Auto-scaling** based on CPU, memory, and custom metrics
- **Rolling updates** with zero downtime
- **Network policies** for security
- **Pod disruption budgets** for reliability
- **Comprehensive monitoring** and alerting
- **TLS termination** with automatic certificates

### Monitoring

The deployment includes:

- **ServiceMonitor** for Prometheus scraping
- **PrometheusRule** for alerting
- **Grafana dashboards** (via ConfigMaps)
- **Custom metrics** for application-specific monitoring

## 🖥️ Standalone Deployment

### Automated Installation

```bash
# Download and run the installer
curl -fsSL https://raw.githubusercontent.com/wongpinter/propermcp/main/examples/deployment/standalone/install.sh | sudo bash

# Or with specific version
PROPERMCP_VERSION=1.0.0 curl -fsSL https://raw.githubusercontent.com/wongpinter/propermcp/main/examples/deployment/standalone/install.sh | sudo bash
```

### Manual Installation

1. **Create user and directories**:
   ```bash
   sudo useradd --system --home /opt/propermcp propermcp
   sudo mkdir -p /opt/propermcp/{bin,config,logs,data}
   sudo chown -R propermcp:propermcp /opt/propermcp
   ```

2. **Download binary**:
   ```bash
   sudo curl -L -o /opt/propermcp/bin/propermcp \
     https://github.com/wongpinter/propermcp/releases/latest/download/propermcp-linux-amd64
   sudo chmod +x /opt/propermcp/bin/propermcp
   ```

3. **Install systemd service**:
   ```bash
   sudo cp standalone/systemd/propermcp.service /etc/systemd/system/
   sudo systemctl daemon-reload
   sudo systemctl enable propermcp
   ```

4. **Start service**:
   ```bash
   sudo systemctl start propermcp
   sudo systemctl status propermcp
   ```

### Configuration

Edit `/opt/propermcp/config/config.yaml`:

```yaml
server:
  host: "0.0.0.0"
  port: 8080
  
logging:
  level: "info"
  file: "/opt/propermcp/logs/propermcp.log"

security:
  rate_limit:
    requests_per_second: 100
```

### Service Management

```bash
# Start service
sudo systemctl start propermcp

# Stop service
sudo systemctl stop propermcp

# Restart service
sudo systemctl restart propermcp

# Check status
sudo systemctl status propermcp

# View logs
sudo journalctl -u propermcp -f

# Enable auto-start
sudo systemctl enable propermcp
```

## 🔧 Environment-Specific Configurations

### Development

```yaml
# docker-compose.override.yml
version: '3.8'
services:
  mcp-server:
    environment:
      - MCP_LOG_LEVEL=debug
      - CORS_ORIGINS=http://localhost:3000,http://localhost:8080
    volumes:
      - ./src:/app/src:ro
    command: ["go", "run", "main.go"]
```

### Staging

```yaml
# Additional environment variables
environment:
  - MCP_LOG_LEVEL=info
  - RATE_LIMIT_RPS=50
  - METRICS_ENABLED=true
  - DATABASE_SSL_MODE=require
```

### Production

```yaml
# Production overrides
environment:
  - MCP_LOG_LEVEL=warn
  - RATE_LIMIT_RPS=1000
  - METRICS_ENABLED=true
  - DATABASE_SSL_MODE=require
  - JWT_SECRET=${JWT_SECRET}
  - DATABASE_PASSWORD=${DATABASE_PASSWORD}
```

## 🔒 Security Considerations

### Docker Security

- Use non-root user in containers
- Enable read-only root filesystem
- Drop unnecessary capabilities
- Use security scanning tools
- Keep base images updated

### Kubernetes Security

- Use Pod Security Standards
- Implement Network Policies
- Use RBAC with least privilege
- Enable audit logging
- Use admission controllers
- Scan images for vulnerabilities

### General Security

- Use TLS for all communications
- Implement proper authentication
- Use secrets management
- Enable audit logging
- Regular security updates
- Monitor for security events

## 📊 Monitoring and Observability

### Metrics

ProperMCP exposes metrics on `/metrics` endpoint:

- `mcp_tool_invocations_total` - Total tool invocations
- `mcp_tool_duration_seconds` - Tool execution duration
- `mcp_active_connections` - Active connections
- `mcp_errors_total` - Total errors

### Logging

Structured JSON logging with fields:

- `timestamp` - ISO 8601 timestamp
- `level` - Log level (debug, info, warn, error)
- `message` - Log message
- `tool` - Tool name (if applicable)
- `operation` - Operation name (if applicable)
- `duration` - Execution duration (if applicable)
- `error` - Error details (if applicable)

### Alerting

Key alerts to configure:

- High error rate (>5%)
- High latency (>1s p95)
- Pod crash looping
- High resource usage (>80%)
- Database connection failures
- Cache connection failures

## 🚀 Performance Tuning

### Resource Allocation

**Development**:
- CPU: 0.1-0.5 cores
- Memory: 128-256 MB

**Production**:
- CPU: 0.5-2 cores
- Memory: 512 MB - 2 GB

### Database Optimization

```yaml
# PostgreSQL settings
max_connections: 100
shared_buffers: 256MB
effective_cache_size: 1GB
work_mem: 4MB
maintenance_work_mem: 64MB
```

### Cache Configuration

```yaml
# Redis settings
maxmemory: 256mb
maxmemory-policy: allkeys-lru
save: 900 1 300 10 60 10000
```

## 🔄 Backup and Recovery

### Database Backup

```bash
# PostgreSQL backup
kubectl exec -n propermcp propermcp-postgres-0 -- \
  pg_dump -U mcpuser mcpdb > backup.sql

# Restore
kubectl exec -i -n propermcp propermcp-postgres-0 -- \
  psql -U mcpuser mcpdb < backup.sql
```

### Configuration Backup

```bash
# Backup configurations
kubectl get configmaps,secrets -n propermcp -o yaml > config-backup.yaml

# Restore
kubectl apply -f config-backup.yaml
```

## 📚 Additional Resources

- [ProperMCP Documentation](../../docs/)
- [API Reference](../../docs/API.md)
- [Getting Started Guide](../../docs/GETTING_STARTED.md)
- [Architecture Overview](../../docs/ARCHITECTURE.md)
- [Contributing Guidelines](../../CONTRIBUTING.md)

## 🆘 Troubleshooting

### Common Issues

1. **Service won't start**:
   ```bash
   # Check logs
   journalctl -u propermcp -n 50
   
   # Check configuration
   /opt/propermcp/bin/propermcp --config-check
   ```

2. **High memory usage**:
   ```bash
   # Check memory usage
   kubectl top pods -n propermcp
   
   # Adjust limits
   kubectl patch deployment propermcp-app -p '{"spec":{"template":{"spec":{"containers":[{"name":"propermcp","resources":{"limits":{"memory":"1Gi"}}}]}}}}'
   ```

3. **Database connection issues**:
   ```bash
   # Test connection
   kubectl exec -n propermcp propermcp-postgres-0 -- psql -U mcpuser -d mcpdb -c "SELECT 1"
   
   # Check network policies
   kubectl get networkpolicies -n propermcp
   ```

### Getting Help

- [GitHub Issues](https://github.com/wongpinter/propermcp/issues)
- [Discussions](https://github.com/wongpinter/propermcp/discussions)
- [Documentation](../../docs/)

Happy deploying! 🚀
