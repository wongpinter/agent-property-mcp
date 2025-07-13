# ProperMCP Deployment Guide

This guide covers deployment strategies, configuration, and best practices for running ProperMCP applications in production environments.

## Table of Contents

- [Production Considerations](#production-considerations)
- [Docker Deployment](#docker-deployment)
- [Kubernetes Deployment](#kubernetes-deployment)
- [Cloud Deployment](#cloud-deployment)
- [Configuration Management](#configuration-management)
- [Security](#security)
- [Monitoring & Logging](#monitoring--logging)
- [Performance Optimization](#performance-optimization)
- [High Availability](#high-availability)

## Production Considerations

### Environment Configuration

```go
type Config struct {
    Server struct {
        Host         string        `env:"SERVER_HOST" default:"0.0.0.0"`
        Port         int           `env:"SERVER_PORT" default:"8080"`
        ReadTimeout  time.Duration `env:"SERVER_READ_TIMEOUT" default:"30s"`
        WriteTimeout time.Duration `env:"SERVER_WRITE_TIMEOUT" default:"30s"`
        IdleTimeout  time.Duration `env:"SERVER_IDLE_TIMEOUT" default:"120s"`
    }
    
    Database struct {
        URL             string `env:"DATABASE_URL" required:"true"`
        MaxOpenConns    int    `env:"DB_MAX_OPEN_CONNS" default:"25"`
        MaxIdleConns    int    `env:"DB_MAX_IDLE_CONNS" default:"25"`
        ConnMaxLifetime time.Duration `env:"DB_CONN_MAX_LIFETIME" default:"5m"`
    }
    
    Security struct {
        JWTSecret     string `env:"JWT_SECRET" required:"true"`
        CORSOrigins   string `env:"CORS_ORIGINS" default:"*"`
        RateLimitRPS  int    `env:"RATE_LIMIT_RPS" default:"100"`
    }
    
    Monitoring struct {
        MetricsEnabled bool   `env:"METRICS_ENABLED" default:"true"`
        MetricsPort    int    `env:"METRICS_PORT" default:"9090"`
        LogLevel       string `env:"LOG_LEVEL" default:"info"`
    }
}

func LoadConfig() (*Config, error) {
    var cfg Config
    if err := env.Parse(&cfg); err != nil {
        return nil, fmt.Errorf("failed to parse config: %w", err)
    }
    return &cfg, nil
}
```

### Production Server Setup

```go
func NewProductionServer(cfg *Config) (*server.Server, error) {
    s := server.NewServer("Production MCP Server", "1.0.0",
        server.WithToolCapabilities(true),
        server.WithPromptCapabilities(true),
        server.WithHost(cfg.Server.Host),
        server.WithPort(cfg.Server.Port),
        server.WithTimeout(cfg.Server.ReadTimeout),
        server.WithCORS(true),
        server.WithRateLimit(cfg.Security.RateLimitRPS),
    )
    
    // Register tools with production configurations
    if err := registerProductionTools(s, cfg); err != nil {
        return nil, fmt.Errorf("failed to register tools: %w", err)
    }
    
    return s, nil
}

func registerProductionTools(s *server.Server, cfg *Config) error {
    // Database tool with connection pooling
    db, err := setupDatabase(cfg.Database.URL, cfg.Database)
    if err != nil {
        return err
    }
    
    dbTool := NewDatabaseTool()
    dbHandler := NewDatabaseHandler(db)
    if err := s.RegisterTool(dbTool, dbHandler); err != nil {
        return err
    }
    
    // Add other production tools...
    return nil
}
```

## Docker Deployment

### Multi-stage Dockerfile

```dockerfile
# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git ca-certificates tzdata

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/main .

# Copy any configuration files
COPY --from=builder /app/config ./config

# Create non-root user
RUN adduser -D -s /bin/sh mcpuser
USER mcpuser

# Expose port
EXPOSE 8080

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/mcp/status || exit 1

# Run the application
CMD ["./main"]
```

### Docker Compose for Development

```yaml
# docker-compose.yml
version: '3.8'

services:
  mcp-server:
    build: .
    ports:
      - "8080:8080"
      - "9090:9090"  # Metrics port
    environment:
      - SERVER_HOST=0.0.0.0
      - SERVER_PORT=8080
      - DATABASE_URL=postgres://user:password@postgres:5432/mcpdb?sslmode=disable
      - JWT_SECRET=your-secret-key
      - LOG_LEVEL=debug
      - METRICS_ENABLED=true
    depends_on:
      - postgres
      - redis
    networks:
      - mcp-network
    restart: unless-stopped

  postgres:
    image: postgres:15-alpine
    environment:
      - POSTGRES_DB=mcpdb
      - POSTGRES_USER=user
      - POSTGRES_PASSWORD=password
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./init.sql:/docker-entrypoint-initdb.d/init.sql
    networks:
      - mcp-network
    restart: unless-stopped

  redis:
    image: redis:7-alpine
    volumes:
      - redis_data:/data
    networks:
      - mcp-network
    restart: unless-stopped

  prometheus:
    image: prom/prometheus:latest
    ports:
      - "9091:9090"
    volumes:
      - ./prometheus.yml:/etc/prometheus/prometheus.yml
      - prometheus_data:/prometheus
    networks:
      - mcp-network
    restart: unless-stopped

  grafana:
    image: grafana/grafana:latest
    ports:
      - "3000:3000"
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=admin
    volumes:
      - grafana_data:/var/lib/grafana
    networks:
      - mcp-network
    restart: unless-stopped

volumes:
  postgres_data:
  redis_data:
  prometheus_data:
  grafana_data:

networks:
  mcp-network:
    driver: bridge
```

### Production Docker Compose

```yaml
# docker-compose.prod.yml
version: '3.8'

services:
  mcp-server:
    image: your-registry/mcp-server:latest
    ports:
      - "8080:8080"
    environment:
      - SERVER_HOST=0.0.0.0
      - DATABASE_URL=${DATABASE_URL}
      - JWT_SECRET=${JWT_SECRET}
      - LOG_LEVEL=info
      - METRICS_ENABLED=true
    deploy:
      replicas: 3
      resources:
        limits:
          cpus: '1'
          memory: 512M
        reservations:
          cpus: '0.5'
          memory: 256M
      restart_policy:
        condition: on-failure
        delay: 5s
        max_attempts: 3
    networks:
      - mcp-network
    logging:
      driver: "json-file"
      options:
        max-size: "10m"
        max-file: "3"

  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf
      - ./ssl:/etc/nginx/ssl
    depends_on:
      - mcp-server
    networks:
      - mcp-network
    restart: unless-stopped

networks:
  mcp-network:
    external: true
```

## Kubernetes Deployment

### Deployment Manifest

```yaml
# k8s/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: mcp-server
  labels:
    app: mcp-server
spec:
  replicas: 3
  selector:
    matchLabels:
      app: mcp-server
  template:
    metadata:
      labels:
        app: mcp-server
    spec:
      containers:
      - name: mcp-server
        image: your-registry/mcp-server:latest
        ports:
        - containerPort: 8080
          name: http
        - containerPort: 9090
          name: metrics
        env:
        - name: SERVER_HOST
          value: "0.0.0.0"
        - name: SERVER_PORT
          value: "8080"
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: mcp-secrets
              key: database-url
        - name: JWT_SECRET
          valueFrom:
            secretKeyRef:
              name: mcp-secrets
              key: jwt-secret
        resources:
          requests:
            memory: "256Mi"
            cpu: "250m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /mcp/status
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /mcp/status
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
        securityContext:
          runAsNonRoot: true
          runAsUser: 1000
          allowPrivilegeEscalation: false
          readOnlyRootFilesystem: true
---
apiVersion: v1
kind: Service
metadata:
  name: mcp-server-service
  labels:
    app: mcp-server
spec:
  selector:
    app: mcp-server
  ports:
  - name: http
    port: 80
    targetPort: 8080
  - name: metrics
    port: 9090
    targetPort: 9090
  type: ClusterIP
---
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  name: mcp-server-ingress
  annotations:
    kubernetes.io/ingress.class: nginx
    cert-manager.io/cluster-issuer: letsencrypt-prod
    nginx.ingress.kubernetes.io/rate-limit: "100"
spec:
  tls:
  - hosts:
    - api.yourdomain.com
    secretName: mcp-server-tls
  rules:
  - host: api.yourdomain.com
    http:
      paths:
      - path: /
        pathType: Prefix
        backend:
          service:
            name: mcp-server-service
            port:
              number: 80
```

### ConfigMap and Secrets

```yaml
# k8s/configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: mcp-config
data:
  LOG_LEVEL: "info"
  METRICS_ENABLED: "true"
  RATE_LIMIT_RPS: "100"
  CORS_ORIGINS: "https://yourdomain.com"
---
apiVersion: v1
kind: Secret
metadata:
  name: mcp-secrets
type: Opaque
data:
  database-url: <base64-encoded-database-url>
  jwt-secret: <base64-encoded-jwt-secret>
```

### Horizontal Pod Autoscaler

```yaml
# k8s/hpa.yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: mcp-server-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: mcp-server
  minReplicas: 3
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
  - type: Resource
    resource:
      name: memory
      target:
        type: Utilization
        averageUtilization: 80
```

## Cloud Deployment

### AWS ECS with Fargate

```json
{
  "family": "mcp-server",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "512",
  "memory": "1024",
  "executionRoleArn": "arn:aws:iam::account:role/ecsTaskExecutionRole",
  "taskRoleArn": "arn:aws:iam::account:role/ecsTaskRole",
  "containerDefinitions": [
    {
      "name": "mcp-server",
      "image": "your-account.dkr.ecr.region.amazonaws.com/mcp-server:latest",
      "portMappings": [
        {
          "containerPort": 8080,
          "protocol": "tcp"
        }
      ],
      "environment": [
        {
          "name": "SERVER_HOST",
          "value": "0.0.0.0"
        }
      ],
      "secrets": [
        {
          "name": "DATABASE_URL",
          "valueFrom": "arn:aws:secretsmanager:region:account:secret:mcp/database-url"
        },
        {
          "name": "JWT_SECRET",
          "valueFrom": "arn:aws:secretsmanager:region:account:secret:mcp/jwt-secret"
        }
      ],
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/mcp-server",
          "awslogs-region": "us-west-2",
          "awslogs-stream-prefix": "ecs"
        }
      },
      "healthCheck": {
        "command": [
          "CMD-SHELL",
          "wget --no-verbose --tries=1 --spider http://localhost:8080/mcp/status || exit 1"
        ],
        "interval": 30,
        "timeout": 5,
        "retries": 3,
        "startPeriod": 60
      }
    }
  ]
}
```

### Google Cloud Run

```yaml
# cloudrun.yaml
apiVersion: serving.knative.dev/v1
kind: Service
metadata:
  name: mcp-server
  annotations:
    run.googleapis.com/ingress: all
spec:
  template:
    metadata:
      annotations:
        autoscaling.knative.dev/minScale: "1"
        autoscaling.knative.dev/maxScale: "10"
        run.googleapis.com/cpu-throttling: "false"
        run.googleapis.com/execution-environment: gen2
    spec:
      containerConcurrency: 100
      timeoutSeconds: 300
      containers:
      - image: gcr.io/your-project/mcp-server:latest
        ports:
        - containerPort: 8080
        env:
        - name: SERVER_HOST
          value: "0.0.0.0"
        - name: SERVER_PORT
          value: "8080"
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: mcp-secrets
              key: database-url
        resources:
          limits:
            cpu: "1"
            memory: "512Mi"
        livenessProbe:
          httpGet:
            path: /mcp/status
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
```

## Configuration Management

### Environment-based Configuration

```go
type Environment string

const (
    Development Environment = "development"
    Staging     Environment = "staging"
    Production  Environment = "production"
)

func LoadEnvironmentConfig(env Environment) (*Config, error) {
    var configFile string
    switch env {
    case Development:
        configFile = "config/development.yaml"
    case Staging:
        configFile = "config/staging.yaml"
    case Production:
        configFile = "config/production.yaml"
    default:
        return nil, fmt.Errorf("unknown environment: %s", env)
    }
    
    // Load base config
    cfg, err := loadConfigFile(configFile)
    if err != nil {
        return nil, err
    }
    
    // Override with environment variables
    if err := env.Parse(cfg); err != nil {
        return nil, err
    }
    
    return cfg, nil
}
```

### Feature Flags

```go
type FeatureFlags struct {
    EnableNewFeature bool `env:"FEATURE_NEW_FEATURE" default:"false"`
    EnableMetrics    bool `env:"FEATURE_METRICS" default:"true"`
    EnableTracing    bool `env:"FEATURE_TRACING" default:"false"`
}

func (s *Server) RegisterToolsWithFeatures(flags *FeatureFlags) error {
    // Always register core tools
    if err := s.registerCoreTools(); err != nil {
        return err
    }
    
    // Register optional tools based on feature flags
    if flags.EnableNewFeature {
        if err := s.registerNewFeatureTools(); err != nil {
            return err
        }
    }
    
    return nil
}
```

## Security

### TLS Configuration

```go
func setupTLS(certFile, keyFile string) *tls.Config {
    cert, err := tls.LoadX509KeyPair(certFile, keyFile)
    if err != nil {
        log.Fatalf("Failed to load TLS certificate: %v", err)
    }
    
    return &tls.Config{
        Certificates: []tls.Certificate{cert},
        MinVersion:   tls.VersionTLS12,
        CipherSuites: []uint16{
            tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
            tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305,
            tls.TLS_ECDHE_RSA_WITH_AES_128_GCM_SHA256,
        },
    }
}

func startSecureServer(s *server.Server, tlsConfig *tls.Config) error {
    httpServer := &http.Server{
        Addr:         ":8443",
        Handler:      s.Handler(),
        TLSConfig:    tlsConfig,
        ReadTimeout:  30 * time.Second,
        WriteTimeout: 30 * time.Second,
        IdleTimeout:  120 * time.Second,
    }
    
    return httpServer.ListenAndServeTLS("", "")
}
```

### Rate Limiting

```go
func setupRateLimit(rps int) gin.HandlerFunc {
    limiter := rate.NewLimiter(rate.Limit(rps), rps*2)
    
    return gin.HandlerFunc(func(c *gin.Context) {
        if !limiter.Allow() {
            c.JSON(429, gin.H{"error": "rate limit exceeded"})
            c.Abort()
            return
        }
        c.Next()
    })
}
```

## Monitoring & Logging

### Structured Logging

```go
func setupLogging(level string) *logrus.Logger {
    logger := logrus.New()
    
    // Set log level
    logLevel, err := logrus.ParseLevel(level)
    if err != nil {
        logLevel = logrus.InfoLevel
    }
    logger.SetLevel(logLevel)
    
    // JSON formatter for production
    logger.SetFormatter(&logrus.JSONFormatter{
        TimestampFormat: time.RFC3339,
    })
    
    return logger
}

// Request logging middleware
func LoggingMiddleware(logger *logrus.Logger) gin.HandlerFunc {
    return gin.HandlerFunc(func(c *gin.Context) {
        start := time.Now()
        path := c.Request.URL.Path
        raw := c.Request.URL.RawQuery
        
        c.Next()
        
        latency := time.Since(start)
        clientIP := c.ClientIP()
        method := c.Request.Method
        statusCode := c.Writer.Status()
        
        if raw != "" {
            path = path + "?" + raw
        }
        
        logger.WithFields(logrus.Fields{
            "status_code": statusCode,
            "latency":     latency,
            "client_ip":   clientIP,
            "method":      method,
            "path":        path,
        }).Info("Request processed")
    })
}
```

### Prometheus Metrics

```go
var (
    requestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "mcp_requests_total",
            Help: "Total number of MCP requests",
        },
        []string{"method", "endpoint", "status"},
    )
    
    requestDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "mcp_request_duration_seconds",
            Help: "Duration of MCP requests",
        },
        []string{"method", "endpoint"},
    )
)

func init() {
    prometheus.MustRegister(requestsTotal, requestDuration)
}

func MetricsMiddleware() gin.HandlerFunc {
    return gin.HandlerFunc(func(c *gin.Context) {
        start := time.Now()
        
        c.Next()
        
        duration := time.Since(start)
        status := fmt.Sprintf("%d", c.Writer.Status())
        
        requestsTotal.WithLabelValues(c.Request.Method, c.FullPath(), status).Inc()
        requestDuration.WithLabelValues(c.Request.Method, c.FullPath()).Observe(duration.Seconds())
    })
}
```

## Performance Optimization

### Connection Pooling

```go
func setupDatabase(databaseURL string, config DatabaseConfig) (*sql.DB, error) {
    db, err := sql.Open("postgres", databaseURL)
    if err != nil {
        return nil, err
    }
    
    // Configure connection pool
    db.SetMaxOpenConns(config.MaxOpenConns)
    db.SetMaxIdleConns(config.MaxIdleConns)
    db.SetConnMaxLifetime(config.ConnMaxLifetime)
    
    // Test connection
    if err := db.Ping(); err != nil {
        return nil, err
    }
    
    return db, nil
}
```

### Caching

```go
type CacheConfig struct {
    RedisURL string        `env:"REDIS_URL"`
    TTL      time.Duration `env:"CACHE_TTL" default:"5m"`
}

func setupCache(config CacheConfig) (*redis.Client, error) {
    opt, err := redis.ParseURL(config.RedisURL)
    if err != nil {
        return nil, err
    }
    
    client := redis.NewClient(opt)
    
    // Test connection
    if err := client.Ping(context.Background()).Err(); err != nil {
        return nil, err
    }
    
    return client, nil
}
```

## High Availability

### Health Checks

```go
type HealthChecker struct {
    db    *sql.DB
    redis *redis.Client
}

func (h *HealthChecker) Check(c *gin.Context) {
    status := map[string]interface{}{
        "status":    "healthy",
        "timestamp": time.Now().UTC(),
        "checks":    make(map[string]interface{}),
    }
    
    // Database health check
    if err := h.db.Ping(); err != nil {
        status["status"] = "unhealthy"
        status["checks"].(map[string]interface{})["database"] = map[string]interface{}{
            "status": "unhealthy",
            "error":  err.Error(),
        }
    } else {
        status["checks"].(map[string]interface{})["database"] = map[string]interface{}{
            "status": "healthy",
        }
    }
    
    // Redis health check
    if err := h.redis.Ping(c.Request.Context()).Err(); err != nil {
        status["status"] = "unhealthy"
        status["checks"].(map[string]interface{})["redis"] = map[string]interface{}{
            "status": "unhealthy",
            "error":  err.Error(),
        }
    } else {
        status["checks"].(map[string]interface{})["redis"] = map[string]interface{}{
            "status": "healthy",
        }
    }
    
    statusCode := 200
    if status["status"] == "unhealthy" {
        statusCode = 503
    }
    
    c.JSON(statusCode, status)
}
```

### Graceful Shutdown

```go
func gracefulShutdown(server *http.Server, logger *logrus.Logger) {
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    
    <-quit
    logger.Info("Shutting down server...")
    
    ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
    defer cancel()
    
    if err := server.Shutdown(ctx); err != nil {
        logger.Fatalf("Server forced to shutdown: %v", err)
    }
    
    logger.Info("Server exited")
}
```

This deployment guide provides comprehensive coverage of production deployment scenarios, from containerization to cloud platforms, with emphasis on security, monitoring, and high availability.
