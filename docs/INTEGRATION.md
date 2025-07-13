# ProperMCP Integration Patterns

This comprehensive guide covers integration patterns, best practices, and real-world examples for integrating ProperMCP with various systems, services, and architectures.

## Table of Contents

- [Service Layer Integration](#service-layer-integration)
- [Database Integration](#database-integration)
- [Message Queue Integration](#message-queue-integration)
- [External API Integration](#external-api-integration)
- [Microservices Integration](#microservices-integration)
- [Web Framework Integration](#web-framework-integration)
- [Authentication & Authorization](#authentication--authorization)
- [Caching Strategies](#caching-strategies)
- [Event-Driven Architecture](#event-driven-architecture)
- [Service Mesh Integration](#service-mesh-integration)
- [Monitoring & Observability](#monitoring--observability)
- [Cloud Platform Integration](#cloud-platform-integration)
- [CI/CD Integration](#cicd-integration)

## Service Layer Integration

### Adapter Pattern

The adapter pattern allows you to integrate MCP with existing business services without modifying the original service code.

```go
// Existing business service
type UserService interface {
    GetUser(ctx context.Context, id string) (*User, error)
    CreateUser(ctx context.Context, user *User) error
    UpdateUser(ctx context.Context, user *User) error
    DeleteUser(ctx context.Context, id string) error
}

// MCP Tool that adapts the service
type UserManagementTool struct {
    name        string
    description string
    operations  []mcp.Operation
}

func NewUserManagementTool() *UserManagementTool {
    return &UserManagementTool{
        name:        "user_management",
        description: "User management operations",
        operations: []mcp.Operation{
            {
                Name:        "get_user",
                Description: "Get user by ID",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("user_id", true, "User ID"),
                },
            },
            {
                Name:        "create_user",
                Description: "Create a new user",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("name", true, "User name"),
                    mcp.WithStringParameter("email", true, "User email"),
                },
            },
        },
    }
}

// MCP Handler that uses the existing service
type UserManagementHandler struct {
    userService UserService
}

func NewUserManagementHandler(userService UserService) *UserManagementHandler {
    return &UserManagementHandler{
        userService: userService,
    }
}

func (h *UserManagementHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "get_user":
        userID, err := getString(args, "user_id")
        if err != nil {
            return nil, err
        }
        
        user, err := h.userService.GetUser(ctx, userID)
        if err != nil {
            return nil, mcp.NewMCPError("user_not_found", err.Error())
        }
        
        return user, nil
        
    case "create_user":
        name, err := getString(args, "name")
        if err != nil {
            return nil, err
        }
        
        email, err := getString(args, "email")
        if err != nil {
            return nil, err
        }
        
        user := &User{
            Name:  name,
            Email: email,
        }
        
        err = h.userService.CreateUser(ctx, user)
        if err != nil {
            return nil, mcp.NewMCPError("create_failed", err.Error())
        }
        
        return map[string]interface{}{
            "user":    user,
            "message": "User created successfully",
        }, nil
        
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
    }
}
```

### Dependency Injection

Use dependency injection to make your MCP handlers testable and flexible:

```go
type Dependencies struct {
    UserService    UserService
    OrderService   OrderService
    EmailService   EmailService
    Logger         *log.Logger
}

func NewMCPServer(deps *Dependencies) *server.Server {
    s := server.NewServer("Business MCP Server", "1.0.0",
        server.WithToolCapabilities(true),
        server.WithPromptCapabilities(true),
    )
    
    // Register user management
    userTool := NewUserManagementTool()
    userHandler := NewUserManagementHandler(deps.UserService)
    s.RegisterTool(userTool, userHandler)
    
    // Register order management
    orderTool := NewOrderManagementTool()
    orderHandler := NewOrderManagementHandler(deps.OrderService, deps.EmailService)
    s.RegisterTool(orderTool, orderHandler)
    
    return s
}
```

## Database Integration

### Connection Pool Management

```go
type DatabaseTool struct {
    name        string
    description string
    operations  []mcp.Operation
}

func NewDatabaseTool() *DatabaseTool {
    return &DatabaseTool{
        name:        "database",
        description: "Database operations with connection pooling",
        operations: []mcp.Operation{
            {
                Name:        "query",
                Description: "Execute a SQL query",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("sql", true, "SQL query to execute"),
                    mcp.WithArrayParameter("params", false, "Query parameters", "any"),
                },
            },
        },
    }
}

type DatabaseHandler struct {
    db *sql.DB
}

func NewDatabaseHandler(db *sql.DB) *DatabaseHandler {
    return &DatabaseHandler{db: db}
}

func (h *DatabaseHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "query":
        sqlQuery, err := getString(args, "sql")
        if err != nil {
            return nil, err
        }
        
        // Get parameters if provided
        var params []interface{}
        if paramsValue, exists := args["params"]; exists {
            if paramsList, ok := paramsValue.([]interface{}); ok {
                params = paramsList
            }
        }
        
        // Execute query with timeout
        ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
        defer cancel()
        
        rows, err := h.db.QueryContext(ctx, sqlQuery, params...)
        if err != nil {
            return nil, mcp.NewMCPError("query_failed", err.Error())
        }
        defer rows.Close()
        
        // Convert rows to map
        columns, err := rows.Columns()
        if err != nil {
            return nil, mcp.NewMCPError("column_error", err.Error())
        }
        
        var results []map[string]interface{}
        for rows.Next() {
            values := make([]interface{}, len(columns))
            valuePtrs := make([]interface{}, len(columns))
            for i := range values {
                valuePtrs[i] = &values[i]
            }
            
            if err := rows.Scan(valuePtrs...); err != nil {
                return nil, mcp.NewMCPError("scan_error", err.Error())
            }
            
            row := make(map[string]interface{})
            for i, col := range columns {
                row[col] = values[i]
            }
            results = append(results, row)
        }
        
        return map[string]interface{}{
            "rows":    results,
            "count":   len(results),
            "columns": columns,
        }, nil
        
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
    }
}

// Database setup with connection pooling
func SetupDatabase() (*sql.DB, error) {
    db, err := sql.Open("postgres", "postgres://user:password@localhost/dbname?sslmode=disable")
    if err != nil {
        return nil, err
    }
    
    // Configure connection pool
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(25)
    db.SetConnMaxLifetime(5 * time.Minute)
    
    // Test connection
    if err := db.Ping(); err != nil {
        return nil, err
    }
    
    return db, nil
}
```

### Transaction Management

```go
type TransactionHandler struct {
    db *sql.DB
}

func (h *TransactionHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "transaction":
        operations, err := getArray(args, "operations")
        if err != nil {
            return nil, err
        }
        
        // Start transaction
        tx, err := h.db.BeginTx(ctx, nil)
        if err != nil {
            return nil, mcp.NewMCPError("transaction_start_failed", err.Error())
        }
        defer tx.Rollback() // Will be ignored if tx.Commit() is called
        
        var results []interface{}
        
        // Execute operations in transaction
        for i, op := range operations {
            opMap, ok := op.(map[string]interface{})
            if !ok {
                return nil, mcp.NewMCPError("invalid_operation", fmt.Sprintf("operation %d is not valid", i))
            }
            
            sql, err := getString(opMap, "sql")
            if err != nil {
                return nil, err
            }
            
            var params []interface{}
            if paramsValue, exists := opMap["params"]; exists {
                if paramsList, ok := paramsValue.([]interface{}); ok {
                    params = paramsList
                }
            }
            
            result, err := tx.ExecContext(ctx, sql, params...)
            if err != nil {
                return nil, mcp.NewMCPError("operation_failed", fmt.Sprintf("operation %d failed: %v", i, err))
            }
            
            rowsAffected, _ := result.RowsAffected()
            results = append(results, map[string]interface{}{
                "operation":     i,
                "rows_affected": rowsAffected,
            })
        }
        
        // Commit transaction
        if err := tx.Commit(); err != nil {
            return nil, mcp.NewMCPError("transaction_commit_failed", err.Error())
        }
        
        return map[string]interface{}{
            "success":    true,
            "operations": len(operations),
            "results":    results,
        }, nil
        
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
    }
}
```

## Message Queue Integration

### Redis Pub/Sub Integration

Redis provides excellent pub/sub capabilities for real-time messaging and caching.

```go
package messaging

import (
    "context"
    "encoding/json"
    "time"

    "github.com/redis/go-redis/v9"
    "repo.nusatek.id/sugeng/propermcp/pkg/mcp"
    "repo.nusatek.id/sugeng/propermcp/pkg/server"
)

type RedisConfig struct {
    Addr     string
    Password string
    DB       int
    PoolSize int
}

type RedisIntegration struct {
    client *redis.Client
    config RedisConfig
}

func NewRedisIntegration(config RedisConfig) *RedisIntegration {
    rdb := redis.NewClient(&redis.Options{
        Addr:     config.Addr,
        Password: config.Password,
        DB:       config.DB,
        PoolSize: config.PoolSize,
    })

    return &RedisIntegration{
        client: rdb,
        config: config,
    }
}

func (r *RedisIntegration) CreateMessagingTool() *MessagingTool {
    return &MessagingTool{
        name:        "redis_messaging",
        description: "Redis pub/sub and caching operations",
        operations: []mcp.Operation{
            {
                Name:        "publish",
                Description: "Publish message to Redis channel",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("channel", true, "Redis channel name"),
                    mcp.WithStringParameter("message", true, "Message to publish"),
                },
            },
            {
                Name:        "subscribe",
                Description: "Subscribe to Redis channel",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("channel", true, "Redis channel name"),
                    mcp.WithNumberParameter("timeout", false, "Timeout in seconds"),
                },
            },
            {
                Name:        "cache_set",
                Description: "Set cache value",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("key", true, "Cache key"),
                    mcp.WithStringParameter("value", true, "Cache value"),
                    mcp.WithNumberParameter("ttl", false, "TTL in seconds"),
                },
            },
            {
                Name:        "cache_get",
                Description: "Get cache value",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("key", true, "Cache key"),
                },
            },
        },
    }
}

type MessagingHandler struct {
    integration *RedisIntegration
}

func NewMessagingHandler(integration *RedisIntegration) *MessagingHandler {
    return &MessagingHandler{integration: integration}
}

func (h *MessagingHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "publish":
        return h.publishMessage(ctx, args)
    case "subscribe":
        return h.subscribeToChannel(ctx, args)
    case "cache_set":
        return h.setCacheValue(ctx, args)
    case "cache_get":
        return h.getCacheValue(ctx, args)
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
    }
}

func (h *MessagingHandler) publishMessage(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    channel, ok := args["channel"].(string)
    if !ok {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid channel parameter")
    }

    message, ok := args["message"].(string)
    if !ok {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid message parameter")
    }

    result := h.integration.client.Publish(ctx, channel, message)
    if err := result.Err(); err != nil {
        return nil, mcp.NewMCPError("redis_error", "Failed to publish message", err.Error())
    }

    return map[string]interface{}{
        "published":    true,
        "subscribers":  result.Val(),
        "channel":      channel,
        "message":      message,
    }, nil
}

func (h *MessagingHandler) setCacheValue(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    key, ok := args["key"].(string)
    if !ok {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid key parameter")
    }

    value, ok := args["value"].(string)
    if !ok {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid value parameter")
    }

    var ttl time.Duration
    if ttlValue, exists := args["ttl"]; exists {
        if ttlFloat, ok := ttlValue.(float64); ok {
            ttl = time.Duration(ttlFloat) * time.Second
        }
    }

    result := h.integration.client.Set(ctx, key, value, ttl)
    if err := result.Err(); err != nil {
        return nil, mcp.NewMCPError("redis_error", "Failed to set cache value", err.Error())
    }

    return map[string]interface{}{
        "cached": true,
        "key":    key,
        "ttl":    ttl.Seconds(),
    }, nil
}
```

### Apache Kafka Integration

Kafka provides robust, scalable message streaming capabilities.

```go
package messaging

import (
    "context"
    "encoding/json"
    "time"

    "github.com/segmentio/kafka-go"
    "repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

type KafkaConfig struct {
    Brokers []string
    Topic   string
    GroupID string
}

type KafkaIntegration struct {
    writer *kafka.Writer
    reader *kafka.Reader
    config KafkaConfig
}

func NewKafkaIntegration(config KafkaConfig) *KafkaIntegration {
    writer := &kafka.Writer{
        Addr:         kafka.TCP(config.Brokers...),
        Topic:        config.Topic,
        Balancer:     &kafka.LeastBytes{},
        WriteTimeout: 10 * time.Second,
        ReadTimeout:  10 * time.Second,
    }

    reader := kafka.NewReader(kafka.ReaderConfig{
        Brokers:  config.Brokers,
        Topic:    config.Topic,
        GroupID:  config.GroupID,
        MinBytes: 10e3, // 10KB
        MaxBytes: 10e6, // 10MB
    })

    return &KafkaIntegration{
        writer: writer,
        reader: reader,
        config: config,
    }
}

func (k *KafkaIntegration) CreateKafkaTool() *KafkaTool {
    return &KafkaTool{
        name:        "kafka_messaging",
        description: "Apache Kafka message streaming operations",
        operations: []mcp.Operation{
            {
                Name:        "produce",
                Description: "Produce message to Kafka topic",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("key", true, "Message key"),
                    mcp.WithStringParameter("value", true, "Message value"),
                    mcp.WithStringParameter("headers", false, "JSON headers"),
                },
            },
            {
                Name:        "consume",
                Description: "Consume message from Kafka topic",
                Parameters: []mcp.ToolParameter{
                    mcp.WithNumberParameter("timeout", false, "Timeout in seconds"),
                },
            },
        },
    }
}

type KafkaHandler struct {
    integration *KafkaIntegration
}

func (h *KafkaHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "produce":
        return h.produceMessage(ctx, args)
    case "consume":
        return h.consumeMessage(ctx, args)
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
    }
}

func (h *KafkaHandler) produceMessage(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    key, ok := args["key"].(string)
    if !ok {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid key parameter")
    }

    value, ok := args["value"].(string)
    if !ok {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid value parameter")
    }

    message := kafka.Message{
        Key:   []byte(key),
        Value: []byte(value),
        Time:  time.Now(),
    }

    // Add headers if provided
    if headersStr, exists := args["headers"]; exists {
        if headersJSON, ok := headersStr.(string); ok {
            var headers map[string]string
            if err := json.Unmarshal([]byte(headersJSON), &headers); err == nil {
                for k, v := range headers {
                    message.Headers = append(message.Headers, kafka.Header{
                        Key:   k,
                        Value: []byte(v),
                    })
                }
            }
        }
    }

    if err := h.integration.writer.WriteMessages(ctx, message); err != nil {
        return nil, mcp.NewMCPError("kafka_error", "Failed to produce message", err.Error())
    }

    return map[string]interface{}{
        "produced": true,
        "key":      key,
        "topic":    h.integration.config.Topic,
    }, nil
}
```

## External API Integration

### HTTP Client with Retry Logic

```go
type ExternalAPITool struct {
    name        string
    description string
    operations  []mcp.Operation
}

func NewExternalAPITool() *ExternalAPITool {
    return &ExternalAPITool{
        name:        "external_api",
        description: "External API integration with retry logic",
        operations: []mcp.Operation{
            {
                Name:        "http_request",
                Description: "Make HTTP request to external API",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("url", true, "Request URL"),
                    mcp.WithStringParameter("method", false, "HTTP method", "GET", "POST", "PUT", "DELETE"),
                    mcp.WithObjectParameter("headers", false, "Request headers", nil),
                    mcp.WithObjectParameter("body", false, "Request body", nil),
                },
            },
        },
    }
}

type ExternalAPIHandler struct {
    client *http.Client
}

func NewExternalAPIHandler() *ExternalAPIHandler {
    return &ExternalAPIHandler{
        client: &http.Client{
            Timeout: 30 * time.Second,
            Transport: &http.Transport{
                MaxIdleConns:        100,
                MaxIdleConnsPerHost: 10,
                IdleConnTimeout:     90 * time.Second,
            },
        },
    }
}

func (h *ExternalAPIHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "http_request":
        url, err := getString(args, "url")
        if err != nil {
            return nil, err
        }
        
        method := getStringDefault(args, "method", "GET")
        
        // Prepare request body
        var body io.Reader
        if bodyValue, exists := args["body"]; exists {
            bodyBytes, err := json.Marshal(bodyValue)
            if err != nil {
                return nil, mcp.NewMCPError("invalid_body", err.Error())
            }
            body = bytes.NewReader(bodyBytes)
        }
        
        // Create request
        req, err := http.NewRequestWithContext(ctx, method, url, body)
        if err != nil {
            return nil, mcp.NewMCPError("request_creation_failed", err.Error())
        }
        
        // Add headers
        if headersValue, exists := args["headers"]; exists {
            if headers, ok := headersValue.(map[string]interface{}); ok {
                for key, value := range headers {
                    if strValue, ok := value.(string); ok {
                        req.Header.Set(key, strValue)
                    }
                }
            }
        }
        
        // Set default content type for POST/PUT
        if (method == "POST" || method == "PUT") && req.Header.Get("Content-Type") == "" {
            req.Header.Set("Content-Type", "application/json")
        }
        
        // Execute request with retry logic
        var resp *http.Response
        var lastErr error
        
        for attempt := 0; attempt < 3; attempt++ {
            resp, lastErr = h.client.Do(req)
            if lastErr == nil && resp.StatusCode < 500 {
                break // Success or client error (don't retry)
            }
            
            if resp != nil {
                resp.Body.Close()
            }
            
            // Wait before retry
            if attempt < 2 {
                time.Sleep(time.Duration(attempt+1) * time.Second)
            }
        }
        
        if lastErr != nil {
            return nil, mcp.NewMCPError("request_failed", lastErr.Error())
        }
        defer resp.Body.Close()
        
        // Read response
        responseBody, err := io.ReadAll(resp.Body)
        if err != nil {
            return nil, mcp.NewMCPError("response_read_failed", err.Error())
        }
        
        // Parse JSON response if possible
        var responseData interface{}
        if err := json.Unmarshal(responseBody, &responseData); err != nil {
            // If not JSON, return as string
            responseData = string(responseBody)
        }
        
        return map[string]interface{}{
            "status_code": resp.StatusCode,
            "headers":     resp.Header,
            "body":        responseData,
            "success":     resp.StatusCode >= 200 && resp.StatusCode < 300,
        }, nil
        
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
    }
}
```

## Microservices Integration

### Service Discovery

```go
type ServiceDiscovery interface {
    GetService(name string) (string, error)
    RegisterService(name, address string) error
}

type MicroserviceTool struct {
    name        string
    description string
    operations  []mcp.Operation
}

func NewMicroserviceTool() *MicroserviceTool {
    return &MicroserviceTool{
        name:        "microservice",
        description: "Microservice communication with service discovery",
        operations: []mcp.Operation{
            {
                Name:        "call_service",
                Description: "Call another microservice",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("service_name", true, "Name of the service to call"),
                    mcp.WithStringParameter("endpoint", true, "Service endpoint"),
                    mcp.WithStringParameter("method", false, "HTTP method", "GET", "POST", "PUT", "DELETE"),
                    mcp.WithObjectParameter("payload", false, "Request payload", nil),
                },
            },
        },
    }
}

type MicroserviceHandler struct {
    client    *http.Client
    discovery ServiceDiscovery
}

func NewMicroserviceHandler(discovery ServiceDiscovery) *MicroserviceHandler {
    return &MicroserviceHandler{
        client: &http.Client{
            Timeout: 30 * time.Second,
        },
        discovery: discovery,
    }
}

func (h *MicroserviceHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "call_service":
        serviceName, err := getString(args, "service_name")
        if err != nil {
            return nil, err
        }
        
        endpoint, err := getString(args, "endpoint")
        if err != nil {
            return nil, err
        }
        
        method := getStringDefault(args, "method", "GET")
        
        // Discover service address
        serviceAddress, err := h.discovery.GetService(serviceName)
        if err != nil {
            return nil, mcp.NewMCPError("service_not_found", err.Error())
        }
        
        // Build full URL
        url := fmt.Sprintf("%s%s", serviceAddress, endpoint)
        
        // Prepare request body
        var body io.Reader
        if payloadValue, exists := args["payload"]; exists {
            payloadBytes, err := json.Marshal(payloadValue)
            if err != nil {
                return nil, mcp.NewMCPError("invalid_payload", err.Error())
            }
            body = bytes.NewReader(payloadBytes)
        }
        
        // Create and execute request
        req, err := http.NewRequestWithContext(ctx, method, url, body)
        if err != nil {
            return nil, mcp.NewMCPError("request_creation_failed", err.Error())
        }
        
        if body != nil {
            req.Header.Set("Content-Type", "application/json")
        }
        
        resp, err := h.client.Do(req)
        if err != nil {
            return nil, mcp.NewMCPError("service_call_failed", err.Error())
        }
        defer resp.Body.Close()
        
        responseBody, err := io.ReadAll(resp.Body)
        if err != nil {
            return nil, mcp.NewMCPError("response_read_failed", err.Error())
        }
        
        var responseData interface{}
        if err := json.Unmarshal(responseBody, &responseData); err != nil {
            responseData = string(responseBody)
        }
        
        return map[string]interface{}{
            "service":     serviceName,
            "endpoint":    endpoint,
            "status_code": resp.StatusCode,
            "response":    responseData,
            "success":     resp.StatusCode >= 200 && resp.StatusCode < 300,
        }, nil
        
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
    }
}
```

## Web Framework Integration

### Gin Integration

```go
func SetupGinWithMCP() *gin.Engine {
    r := gin.Default()
    
    // Create MCP server
    mcpServer := server.NewServer("Web App MCP Server", "1.0.0",
        server.WithToolCapabilities(true),
        server.WithPromptCapabilities(true),
    )
    
    // Register tools
    calculatorTool := NewCalculatorTool()
    calculatorHandler := &CalculatorHandler{}
    mcpServer.RegisterTool(calculatorTool, calculatorHandler)
    
    // Mount MCP endpoints under /api/mcp
    mcpGroup := r.Group("/api/mcp")
    {
        mcpGroup.GET("/status", func(c *gin.Context) {
            status := mcpServer.GetStatus()
            c.JSON(200, status)
        })
        
        mcpGroup.GET("/tools", func(c *gin.Context) {
            tools := mcpServer.GetTools()
            c.JSON(200, gin.H{"tools": tools})
        })
        
        mcpGroup.POST("/tools/invoke", func(c *gin.Context) {
            var request struct {
                ToolName      string                 `json:"tool_name"`
                OperationName string                 `json:"operation_name"`
                Arguments     map[string]interface{} `json:"arguments"`
            }
            
            if err := c.ShouldBindJSON(&request); err != nil {
                c.JSON(400, gin.H{"error": "invalid request"})
                return
            }
            
            result, err := mcpServer.InvokeTool(c.Request.Context(), request.ToolName, request.OperationName, request.Arguments)
            if err != nil {
                c.JSON(500, gin.H{"error": err.Error()})
                return
            }
            
            c.JSON(200, gin.H{"result": result})
        })
    }
    
    return r
}
```

### Echo Integration

```go
func SetupEchoWithMCP() *echo.Echo {
    e := echo.New()
    
    // Create MCP server
    mcpServer := server.NewServer("Echo MCP Server", "1.0.0",
        server.WithToolCapabilities(true),
    )
    
    // Register tools
    calculatorTool := NewCalculatorTool()
    calculatorHandler := &CalculatorHandler{}
    mcpServer.RegisterTool(calculatorTool, calculatorHandler)
    
    // MCP middleware
    e.Use(func(next echo.HandlerFunc) echo.HandlerFunc {
        return func(c echo.Context) error {
            c.Set("mcp_server", mcpServer)
            return next(c)
        }
    })
    
    // MCP routes
    mcpGroup := e.Group("/api/mcp")
    mcpGroup.GET("/status", func(c echo.Context) error {
        server := c.Get("mcp_server").(*server.Server)
        status := server.GetStatus()
        return c.JSON(200, status)
    })
    
    mcpGroup.POST("/tools/invoke", func(c echo.Context) error {
        server := c.Get("mcp_server").(*server.Server)
        
        var request struct {
            ToolName      string                 `json:"tool_name"`
            OperationName string                 `json:"operation_name"`
            Arguments     map[string]interface{} `json:"arguments"`
        }
        
        if err := c.Bind(&request); err != nil {
            return c.JSON(400, map[string]string{"error": "invalid request"})
        }
        
        result, err := server.InvokeTool(c.Request().Context(), request.ToolName, request.OperationName, request.Arguments)
        if err != nil {
            return c.JSON(500, map[string]string{"error": err.Error()})
        }
        
        return c.JSON(200, map[string]interface{}{"result": result})
    })
    
    return e
}
```

## Caching Strategies

### Multi-Level Caching

Implement sophisticated caching strategies with multiple cache levels for optimal performance.

```go
package caching

import (
    "context"
    "encoding/json"
    "fmt"
    "sync"
    "time"

    "github.com/redis/go-redis/v9"
    "repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

type CacheLevel int

const (
    MemoryCache CacheLevel = iota
    RedisCache
    DatabaseCache
)

type CacheConfig struct {
    MemoryTTL time.Duration
    RedisTTL  time.Duration
    MaxMemoryItems int
}

type MultiLevelCache struct {
    memory    map[string]*CacheItem
    memoryMux sync.RWMutex
    redis     *redis.Client
    config    CacheConfig
}

type CacheItem struct {
    Value     interface{}
    ExpiresAt time.Time
}

func NewMultiLevelCache(redisClient *redis.Client, config CacheConfig) *MultiLevelCache {
    return &MultiLevelCache{
        memory: make(map[string]*CacheItem),
        redis:  redisClient,
        config: config,
    }
}

func (c *MultiLevelCache) CreateCacheTool() *CacheTool {
    return &CacheTool{
        name:        "multi_cache",
        description: "Multi-level caching operations",
        operations: []mcp.Operation{
            {
                Name:        "get",
                Description: "Get value from cache with fallback strategy",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("key", true, "Cache key"),
                    mcp.WithStringParameter("fallback_source", false, "Fallback data source"),
                },
            },
            {
                Name:        "set",
                Description: "Set value in all cache levels",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("key", true, "Cache key"),
                    mcp.WithStringParameter("value", true, "Cache value"),
                    mcp.WithNumberParameter("ttl", false, "TTL in seconds"),
                },
            },
            {
                Name:        "invalidate",
                Description: "Invalidate cache key across all levels",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("key", true, "Cache key to invalidate"),
                },
            },
            {
                Name:        "warm_cache",
                Description: "Pre-populate cache with data",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("source", true, "Data source for warming"),
                    mcp.WithStringParameter("pattern", false, "Key pattern to warm"),
                },
            },
        },
    }
}

type CacheHandler struct {
    cache *MultiLevelCache
}

func (h *CacheHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "get":
        return h.getCacheValue(ctx, args)
    case "set":
        return h.setCacheValue(ctx, args)
    case "invalidate":
        return h.invalidateCache(ctx, args)
    case "warm_cache":
        return h.warmCache(ctx, args)
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
    }
}

func (h *CacheHandler) getCacheValue(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    key, ok := args["key"].(string)
    if !ok {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid key parameter")
    }

    // Try memory cache first
    if value, found := h.getFromMemory(key); found {
        return map[string]interface{}{
            "value":      value,
            "cache_hit":  true,
            "cache_level": "memory",
        }, nil
    }

    // Try Redis cache
    if value, found := h.getFromRedis(ctx, key); found {
        // Store in memory for next time
        h.setInMemory(key, value, h.cache.config.MemoryTTL)
        return map[string]interface{}{
            "value":      value,
            "cache_hit":  true,
            "cache_level": "redis",
        }, nil
    }

    // Cache miss - check if fallback source is provided
    if fallbackSource, exists := args["fallback_source"]; exists {
        if source, ok := fallbackSource.(string); ok {
            value, err := h.fetchFromFallback(ctx, source, key)
            if err != nil {
                return nil, err
            }

            // Store in all cache levels
            h.setInAllLevels(ctx, key, value)

            return map[string]interface{}{
                "value":       value,
                "cache_hit":   false,
                "cache_level": "fallback",
                "source":      source,
            }, nil
        }
    }

    return map[string]interface{}{
        "cache_hit": false,
        "message":   "Key not found in any cache level",
    }, nil
}

func (h *CacheHandler) getFromMemory(key string) (interface{}, bool) {
    h.cache.memoryMux.RLock()
    defer h.cache.memoryMux.RUnlock()

    item, exists := h.cache.memory[key]
    if !exists || time.Now().After(item.ExpiresAt) {
        return nil, false
    }

    return item.Value, true
}

func (h *CacheHandler) setInMemory(key string, value interface{}, ttl time.Duration) {
    h.cache.memoryMux.Lock()
    defer h.cache.memoryMux.Unlock()

    // Simple LRU eviction if memory cache is full
    if len(h.cache.memory) >= h.cache.config.MaxMemoryItems {
        // Remove oldest item (simplified)
        for k := range h.cache.memory {
            delete(h.cache.memory, k)
            break
        }
    }

    h.cache.memory[key] = &CacheItem{
        Value:     value,
        ExpiresAt: time.Now().Add(ttl),
    }
}
```

### Cache-Aside Pattern

```go
package caching

import (
    "context"
    "encoding/json"
    "time"

    "repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

type CacheAsideHandler struct {
    cache      *MultiLevelCache
    dataSource DataSource
}

type DataSource interface {
    Get(ctx context.Context, key string) (interface{}, error)
    Set(ctx context.Context, key string, value interface{}) error
}

func (h *CacheAsideHandler) GetWithCacheAside(ctx context.Context, key string) (interface{}, error) {
    // 1. Try to get from cache
    if value, found := h.cache.Get(ctx, key); found {
        return value, nil
    }

    // 2. Cache miss - get from data source
    value, err := h.dataSource.Get(ctx, key)
    if err != nil {
        return nil, mcp.NewMCPError("data_source_error", "Failed to fetch from data source", err.Error())
    }

    // 3. Store in cache for future requests
    if err := h.cache.Set(ctx, key, value, 5*time.Minute); err != nil {
        // Log error but don't fail the request
        // Cache errors shouldn't break the application
    }

    return value, nil
}

func (h *CacheAsideHandler) UpdateWithCacheAside(ctx context.Context, key string, value interface{}) error {
    // 1. Update the data source
    if err := h.dataSource.Set(ctx, key, value); err != nil {
        return mcp.NewMCPError("data_source_error", "Failed to update data source", err.Error())
    }

    // 2. Invalidate cache to ensure consistency
    if err := h.cache.Delete(ctx, key); err != nil {
        // Log error but don't fail the request
    }

    return nil
}
```

## Event-Driven Architecture

### Event Sourcing Integration

```go
package events

import (
    "context"
    "encoding/json"
    "time"

    "repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

type Event struct {
    ID          string                 `json:"id"`
    Type        string                 `json:"type"`
    AggregateID string                 `json:"aggregate_id"`
    Data        map[string]interface{} `json:"data"`
    Metadata    map[string]interface{} `json:"metadata"`
    Timestamp   time.Time              `json:"timestamp"`
    Version     int                    `json:"version"`
}

type EventStore interface {
    SaveEvent(ctx context.Context, event *Event) error
    GetEvents(ctx context.Context, aggregateID string, fromVersion int) ([]*Event, error)
    GetEventsByType(ctx context.Context, eventType string, limit int) ([]*Event, error)
}

type EventSourcingTool struct {
    name        string
    description string
    operations  []mcp.Operation
}

func NewEventSourcingTool() *EventSourcingTool {
    return &EventSourcingTool{
        name:        "event_sourcing",
        description: "Event sourcing and CQRS operations",
        operations: []mcp.Operation{
            {
                Name:        "save_event",
                Description: "Save event to event store",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("event_type", true, "Type of event"),
                    mcp.WithStringParameter("aggregate_id", true, "Aggregate identifier"),
                    mcp.WithStringParameter("data", true, "Event data as JSON"),
                    mcp.WithStringParameter("metadata", false, "Event metadata as JSON"),
                },
            },
            {
                Name:        "get_events",
                Description: "Get events for aggregate",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("aggregate_id", true, "Aggregate identifier"),
                    mcp.WithNumberParameter("from_version", false, "Starting version"),
                },
            },
            {
                Name:        "replay_events",
                Description: "Replay events to rebuild aggregate state",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("aggregate_id", true, "Aggregate identifier"),
                    mcp.WithNumberParameter("to_version", false, "Target version"),
                },
            },
        },
    }
}

type EventSourcingHandler struct {
    eventStore EventStore
    projectors map[string]EventProjector
}

type EventProjector interface {
    Project(ctx context.Context, event *Event) error
    GetProjectionName() string
}

func (h *EventSourcingHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "save_event":
        return h.saveEvent(ctx, args)
    case "get_events":
        return h.getEvents(ctx, args)
    case "replay_events":
        return h.replayEvents(ctx, args)
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
    }
}

func (h *EventSourcingHandler) saveEvent(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    eventType, ok := args["event_type"].(string)
    if !ok {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid event_type parameter")
    }

    aggregateID, ok := args["aggregate_id"].(string)
    if !ok {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid aggregate_id parameter")
    }

    dataStr, ok := args["data"].(string)
    if !ok {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid data parameter")
    }

    var data map[string]interface{}
    if err := json.Unmarshal([]byte(dataStr), &data); err != nil {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid JSON in data parameter", err.Error())
    }

    event := &Event{
        ID:          generateEventID(),
        Type:        eventType,
        AggregateID: aggregateID,
        Data:        data,
        Timestamp:   time.Now(),
        Version:     1, // This should be calculated based on existing events
    }

    // Add metadata if provided
    if metadataStr, exists := args["metadata"]; exists {
        if metaStr, ok := metadataStr.(string); ok {
            var metadata map[string]interface{}
            if err := json.Unmarshal([]byte(metaStr), &metadata); err == nil {
                event.Metadata = metadata
            }
        }
    }

    if err := h.eventStore.SaveEvent(ctx, event); err != nil {
        return nil, mcp.NewMCPError("event_store_error", "Failed to save event", err.Error())
    }

    // Project event to read models
    for _, projector := range h.projectors {
        if err := projector.Project(ctx, event); err != nil {
            // Log error but don't fail the event save
            // Projections can be rebuilt later
        }
    }

    return map[string]interface{}{
        "event_id":     event.ID,
        "saved":        true,
        "aggregate_id": aggregateID,
        "version":      event.Version,
    }, nil
}

func generateEventID() string {
    // Implementation for generating unique event IDs
    return fmt.Sprintf("evt_%d", time.Now().UnixNano())
}
```

## Authentication & Authorization

### JWT Authentication

```go
type AuthenticatedHandler struct {
    handler ToolHandler
    jwtKey  []byte
}

func NewAuthenticatedHandler(handler ToolHandler, jwtKey []byte) *AuthenticatedHandler {
    return &AuthenticatedHandler{
        handler: handler,
        jwtKey:  jwtKey,
    }
}

func (h *AuthenticatedHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    // Extract JWT token from context
    token, ok := ctx.Value("jwt_token").(string)
    if !ok {
        return nil, mcp.NewMCPError(mcp.ErrorCodeUnauthorized, "missing authentication token")
    }
    
    // Validate JWT token
    claims, err := h.validateJWT(token)
    if err != nil {
        return nil, mcp.NewMCPError(mcp.ErrorCodeUnauthorized, "invalid token")
    }
    
    // Add user info to context
    ctx = context.WithValue(ctx, "user_id", claims["user_id"])
    ctx = context.WithValue(ctx, "user_role", claims["role"])
    
    // Call the wrapped handler
    return h.handler.Handle(ctx, operation, args)
}

func (h *AuthenticatedHandler) validateJWT(tokenString string) (map[string]interface{}, error) {
    token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
        if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
            return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
        }
        return h.jwtKey, nil
    })
    
    if err != nil {
        return nil, err
    }
    
    if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
        return claims, nil
    }
    
    return nil, fmt.Errorf("invalid token")
}
```

### Role-Based Access Control

```go
type RBACHandler struct {
    handler         ToolHandler
    requiredRole    string
    requiredPermissions []string
}

func NewRBACHandler(handler ToolHandler, requiredRole string, permissions ...string) *RBACHandler {
    return &RBACHandler{
        handler:             handler,
        requiredRole:        requiredRole,
        requiredPermissions: permissions,
    }
}

func (h *RBACHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    // Get user role from context
    userRole, ok := ctx.Value("user_role").(string)
    if !ok {
        return nil, mcp.NewMCPError(mcp.ErrorCodeUnauthorized, "user role not found")
    }
    
    // Check role
    if !h.hasRequiredRole(userRole) {
        return nil, mcp.NewMCPError(mcp.ErrorCodeForbidden, "insufficient role")
    }
    
    // Check permissions
    userPermissions, ok := ctx.Value("user_permissions").([]string)
    if !ok {
        userPermissions = []string{}
    }
    
    if !h.hasRequiredPermissions(userPermissions) {
        return nil, mcp.NewMCPError(mcp.ErrorCodeForbidden, "insufficient permissions")
    }
    
    return h.handler.Handle(ctx, operation, args)
}

func (h *RBACHandler) hasRequiredRole(userRole string) bool {
    if h.requiredRole == "" {
        return true
    }
    
    // Define role hierarchy
    roleHierarchy := map[string]int{
        "user":  1,
        "admin": 2,
        "super": 3,
    }
    
    userLevel := roleHierarchy[userRole]
    requiredLevel := roleHierarchy[h.requiredRole]
    
    return userLevel >= requiredLevel
}

func (h *RBACHandler) hasRequiredPermissions(userPermissions []string) bool {
    if len(h.requiredPermissions) == 0 {
        return true
    }
    
    userPermSet := make(map[string]bool)
    for _, perm := range userPermissions {
        userPermSet[perm] = true
    }
    
    for _, requiredPerm := range h.requiredPermissions {
        if !userPermSet[requiredPerm] {
            return false
        }
    }
    
    return true
}
```

## Monitoring & Observability

### Metrics Collection

```go
type MetricsHandler struct {
    handler ToolHandler
    metrics *prometheus.CounterVec
    latency *prometheus.HistogramVec
}

func NewMetricsHandler(handler ToolHandler) *MetricsHandler {
    metrics := prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "mcp_tool_calls_total",
            Help: "Total number of MCP tool calls",
        },
        []string{"tool", "operation", "status"},
    )
    
    latency := prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "mcp_tool_call_duration_seconds",
            Help: "Duration of MCP tool calls",
        },
        []string{"tool", "operation"},
    )
    
    prometheus.MustRegister(metrics, latency)
    
    return &MetricsHandler{
        handler: handler,
        metrics: metrics,
        latency: latency,
    }
}

func (h *MetricsHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    start := time.Now()
    
    // Get tool name from context
    toolName, _ := ctx.Value("tool_name").(string)
    
    result, err := h.handler.Handle(ctx, operation, args)
    
    duration := time.Since(start)
    
    // Record metrics
    status := "success"
    if err != nil {
        status = "error"
    }
    
    h.metrics.WithLabelValues(toolName, operation, status).Inc()
    h.latency.WithLabelValues(toolName, operation).Observe(duration.Seconds())
    
    return result, err
}
```

### Distributed Tracing

```go
type TracingHandler struct {
    handler ToolHandler
    tracer  opentracing.Tracer
}

func NewTracingHandler(handler ToolHandler, tracer opentracing.Tracer) *TracingHandler {
    return &TracingHandler{
        handler: handler,
        tracer:  tracer,
    }
}

func (h *TracingHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    // Start span
    span, ctx := opentracing.StartSpanFromContext(ctx, fmt.Sprintf("mcp.tool.%s", operation))
    defer span.Finish()
    
    // Add tags
    toolName, _ := ctx.Value("tool_name").(string)
    span.SetTag("tool.name", toolName)
    span.SetTag("tool.operation", operation)
    
    // Add arguments as logs
    span.LogFields(
        log.Object("arguments", args),
    )
    
    result, err := h.handler.Handle(ctx, operation, args)
    
    if err != nil {
        span.SetTag("error", true)
        span.LogFields(
            log.String("error.message", err.Error()),
        )
    }
    
    return result, err
}

## Service Mesh Integration

### Istio Integration

ProperMCP integrates seamlessly with Istio service mesh for advanced traffic management, security, and observability.

```go
package servicemesh

import (
    "context"
    "fmt"
    "net/http"

    "repo.nusatek.id/sugeng/propermcp/pkg/mcp"
    "repo.nusatek.id/sugeng/propermcp/pkg/server"
)

type IstioConfig struct {
    ServiceName      string
    ServiceVersion   string
    Namespace        string
    EnableTracing    bool
    EnableMetrics    bool
    TLSMode          string
}

type IstioIntegration struct {
    config IstioConfig
    server *server.Server
}

func NewIstioIntegration(config IstioConfig, mcpServer *server.Server) *IstioIntegration {
    return &IstioIntegration{
        config: config,
        server: mcpServer,
    }
}

func (i *IstioIntegration) ConfigureServer() error {
    // Add Istio-specific headers middleware
    i.server.Use(i.istioHeadersMiddleware())

    // Add circuit breaker middleware
    i.server.Use(i.circuitBreakerMiddleware())

    // Add retry middleware
    i.server.Use(i.retryMiddleware())

    return nil
}

func (i *IstioIntegration) istioHeadersMiddleware() server.Middleware {
    return func(next server.Handler) server.Handler {
        return server.HandlerFunc(func(ctx context.Context, req *server.Request) (*server.Response, error) {
            // Add Istio tracing headers
            if i.config.EnableTracing {
                ctx = i.addTracingHeaders(ctx, req)
            }

            // Add service mesh metadata
            ctx = context.WithValue(ctx, "service_name", i.config.ServiceName)
            ctx = context.WithValue(ctx, "service_version", i.config.ServiceVersion)
            ctx = context.WithValue(ctx, "namespace", i.config.Namespace)

            return next.Handle(ctx, req)
        })
    }
}

func (i *IstioIntegration) addTracingHeaders(ctx context.Context, req *server.Request) context.Context {
    // Extract and propagate Istio tracing headers
    tracingHeaders := []string{
        "x-request-id",
        "x-b3-traceid",
        "x-b3-spanid",
        "x-b3-parentspanid",
        "x-b3-sampled",
        "x-b3-flags",
        "x-ot-span-context",
    }

    for _, header := range tracingHeaders {
        if value := req.Headers.Get(header); value != "" {
            ctx = context.WithValue(ctx, header, value)
        }
    }

    return ctx
}

func (i *IstioIntegration) CreateServiceMeshTool() *ServiceMeshTool {
    return &ServiceMeshTool{
        name:        "service_mesh",
        description: "Service mesh operations and traffic management",
        operations: []mcp.Operation{
            {
                Name:        "get_service_info",
                Description: "Get service mesh information",
                Parameters:  []mcp.ToolParameter{},
            },
            {
                Name:        "check_circuit_breaker",
                Description: "Check circuit breaker status",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("service", true, "Target service name"),
                },
            },
            {
                Name:        "get_traffic_policy",
                Description: "Get current traffic policy",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("destination", true, "Destination service"),
                },
            },
        },
    }
}

type ServiceMeshHandler struct {
    integration *IstioIntegration
}

func (h *ServiceMeshHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "get_service_info":
        return h.getServiceInfo(ctx)
    case "check_circuit_breaker":
        return h.checkCircuitBreaker(ctx, args)
    case "get_traffic_policy":
        return h.getTrafficPolicy(ctx, args)
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
    }
}

func (h *ServiceMeshHandler) getServiceInfo(ctx context.Context) (interface{}, error) {
    return map[string]interface{}{
        "service_name":    h.integration.config.ServiceName,
        "service_version": h.integration.config.ServiceVersion,
        "namespace":       h.integration.config.Namespace,
        "tls_mode":        h.integration.config.TLSMode,
        "tracing_enabled": h.integration.config.EnableTracing,
        "metrics_enabled": h.integration.config.EnableMetrics,
        "mesh_version":    "1.19.0", // This would be detected dynamically
    }, nil
}
```

### Linkerd Integration

```go
package servicemesh

import (
    "context"
    "net/http"

    "repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

type LinkerdConfig struct {
    ServiceName    string
    ServiceProfile string
    TrafficSplit   map[string]int // service -> weight
}

type LinkerdIntegration struct {
    config LinkerdConfig
}

func NewLinkerdIntegration(config LinkerdConfig) *LinkerdIntegration {
    return &LinkerdIntegration{config: config}
}

func (l *LinkerdIntegration) CreateLinkerdTool() *LinkerdTool {
    return &LinkerdTool{
        name:        "linkerd_mesh",
        description: "Linkerd service mesh operations",
        operations: []mcp.Operation{
            {
                Name:        "get_service_profile",
                Description: "Get Linkerd service profile",
                Parameters:  []mcp.ToolParameter{},
            },
            {
                Name:        "update_traffic_split",
                Description: "Update traffic split configuration",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("config", true, "Traffic split configuration as JSON"),
                },
            },
        },
    }
}

type LinkerdHandler struct {
    integration *LinkerdIntegration
}

func (h *LinkerdHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "get_service_profile":
        return h.getServiceProfile(ctx)
    case "update_traffic_split":
        return h.updateTrafficSplit(ctx, args)
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
    }
}

func (h *LinkerdHandler) getServiceProfile(ctx context.Context) (interface{}, error) {
    return map[string]interface{}{
        "service_name":    h.integration.config.ServiceName,
        "service_profile": h.integration.config.ServiceProfile,
        "traffic_split":   h.integration.config.TrafficSplit,
        "mesh_type":       "linkerd",
    }, nil
}
```

## Cloud Platform Integration

### AWS Integration

```go
package cloud

import (
    "context"
    "encoding/json"

    "github.com/aws/aws-sdk-go-v2/aws"
    "github.com/aws/aws-sdk-go-v2/config"
    "github.com/aws/aws-sdk-go-v2/service/s3"
    "github.com/aws/aws-sdk-go-v2/service/dynamodb"
    "github.com/aws/aws-sdk-go-v2/service/lambda"
    "repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

type AWSConfig struct {
    Region          string
    AccessKeyID     string
    SecretAccessKey string
    SessionToken    string
}

type AWSIntegration struct {
    config    AWSConfig
    awsConfig aws.Config
    s3Client  *s3.Client
    dbClient  *dynamodb.Client
    lambdaClient *lambda.Client
}

func NewAWSIntegration(config AWSConfig) (*AWSIntegration, error) {
    cfg, err := awsconfig.LoadDefaultConfig(context.TODO(),
        awsconfig.WithRegion(config.Region),
    )
    if err != nil {
        return nil, err
    }

    return &AWSIntegration{
        config:       config,
        awsConfig:    cfg,
        s3Client:     s3.NewFromConfig(cfg),
        dbClient:     dynamodb.NewFromConfig(cfg),
        lambdaClient: lambda.NewFromConfig(cfg),
    }, nil
}

func (a *AWSIntegration) CreateAWSTool() *AWSTool {
    return &AWSTool{
        name:        "aws_services",
        description: "AWS cloud services integration",
        operations: []mcp.Operation{
            {
                Name:        "s3_upload",
                Description: "Upload file to S3",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("bucket", true, "S3 bucket name"),
                    mcp.WithStringParameter("key", true, "Object key"),
                    mcp.WithStringParameter("content", true, "File content"),
                    mcp.WithStringParameter("content_type", false, "Content type"),
                },
            },
            {
                Name:        "dynamodb_put",
                Description: "Put item in DynamoDB",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("table", true, "DynamoDB table name"),
                    mcp.WithStringParameter("item", true, "Item data as JSON"),
                },
            },
            {
                Name:        "lambda_invoke",
                Description: "Invoke Lambda function",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("function_name", true, "Lambda function name"),
                    mcp.WithStringParameter("payload", false, "Function payload as JSON"),
                    mcp.WithStringParameter("invocation_type", false, "Invocation type", "RequestResponse", "Event"),
                },
            },
        },
    }
}

type AWSHandler struct {
    integration *AWSIntegration
}

func (h *AWSHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "s3_upload":
        return h.s3Upload(ctx, args)
    case "dynamodb_put":
        return h.dynamoDBPut(ctx, args)
    case "lambda_invoke":
        return h.lambdaInvoke(ctx, args)
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
    }
}

func (h *AWSHandler) s3Upload(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    bucket, ok := args["bucket"].(string)
    if !ok {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid bucket parameter")
    }

    key, ok := args["key"].(string)
    if !ok {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid key parameter")
    }

    content, ok := args["content"].(string)
    if !ok {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid content parameter")
    }

    contentType := "application/octet-stream"
    if ct, exists := args["content_type"]; exists {
        if ctStr, ok := ct.(string); ok {
            contentType = ctStr
        }
    }

    input := &s3.PutObjectInput{
        Bucket:      aws.String(bucket),
        Key:         aws.String(key),
        Body:        strings.NewReader(content),
        ContentType: aws.String(contentType),
    }

    result, err := h.integration.s3Client.PutObject(ctx, input)
    if err != nil {
        return nil, mcp.NewMCPError("s3_upload_failed", "Failed to upload to S3", err.Error())
    }

    return map[string]interface{}{
        "bucket":     bucket,
        "key":        key,
        "etag":       aws.ToString(result.ETag),
        "version_id": aws.ToString(result.VersionId),
        "uploaded":   true,
    }, nil
}
```

### Google Cloud Platform Integration

```go
package cloud

import (
    "context"
    "encoding/json"

    "cloud.google.com/go/storage"
    "cloud.google.com/go/firestore"
    "cloud.google.com/go/functions/apiv1"
    "repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

type GCPConfig struct {
    ProjectID           string
    ServiceAccountKey   string
    DefaultRegion       string
}

type GCPIntegration struct {
    config         GCPConfig
    storageClient  *storage.Client
    firestoreClient *firestore.Client
    functionsClient *functions.CloudFunctionsClient
}

func NewGCPIntegration(config GCPConfig) (*GCPIntegration, error) {
    ctx := context.Background()

    storageClient, err := storage.NewClient(ctx)
    if err != nil {
        return nil, err
    }

    firestoreClient, err := firestore.NewClient(ctx, config.ProjectID)
    if err != nil {
        return nil, err
    }

    functionsClient, err := functions.NewCloudFunctionsClient(ctx)
    if err != nil {
        return nil, err
    }

    return &GCPIntegration{
        config:          config,
        storageClient:   storageClient,
        firestoreClient: firestoreClient,
        functionsClient: functionsClient,
    }, nil
}

func (g *GCPIntegration) CreateGCPTool() *GCPTool {
    return &GCPTool{
        name:        "gcp_services",
        description: "Google Cloud Platform services integration",
        operations: []mcp.Operation{
            {
                Name:        "storage_upload",
                Description: "Upload file to Cloud Storage",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("bucket", true, "Storage bucket name"),
                    mcp.WithStringParameter("object", true, "Object name"),
                    mcp.WithStringParameter("content", true, "File content"),
                },
            },
            {
                Name:        "firestore_set",
                Description: "Set document in Firestore",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("collection", true, "Firestore collection"),
                    mcp.WithStringParameter("document", true, "Document ID"),
                    mcp.WithStringParameter("data", true, "Document data as JSON"),
                },
            },
            {
                Name:        "function_call",
                Description: "Call Cloud Function",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("function_name", true, "Function name"),
                    mcp.WithStringParameter("data", false, "Function data as JSON"),
                },
            },
        },
    }
}

type GCPHandler struct {
    integration *GCPIntegration
}

func (h *GCPHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "storage_upload":
        return h.storageUpload(ctx, args)
    case "firestore_set":
        return h.firestoreSet(ctx, args)
    case "function_call":
        return h.functionCall(ctx, args)
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
    }
}
```

## CI/CD Integration

### GitHub Actions Integration

```go
package cicd

import (
    "context"
    "encoding/json"
    "net/http"

    "repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

type GitHubActionsConfig struct {
    Token        string
    Repository   string
    WorkflowFile string
}

type GitHubActionsIntegration struct {
    config GitHubActionsConfig
    client *http.Client
}

func NewGitHubActionsIntegration(config GitHubActionsConfig) *GitHubActionsIntegration {
    return &GitHubActionsIntegration{
        config: config,
        client: &http.Client{},
    }
}

func (g *GitHubActionsIntegration) CreateCICDTool() *CICDTool {
    return &CICDTool{
        name:        "github_actions",
        description: "GitHub Actions CI/CD integration",
        operations: []mcp.Operation{
            {
                Name:        "trigger_workflow",
                Description: "Trigger GitHub Actions workflow",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("ref", false, "Git reference (branch/tag)"),
                    mcp.WithStringParameter("inputs", false, "Workflow inputs as JSON"),
                },
            },
            {
                Name:        "get_workflow_runs",
                Description: "Get workflow run history",
                Parameters: []mcp.ToolParameter{
                    mcp.WithNumberParameter("limit", false, "Number of runs to fetch"),
                    mcp.WithStringParameter("status", false, "Filter by status"),
                },
            },
        },
    }
}

type CICDHandler struct {
    integration *GitHubActionsIntegration
}

func (h *CICDHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "trigger_workflow":
        return h.triggerWorkflow(ctx, args)
    case "get_workflow_runs":
        return h.getWorkflowRuns(ctx, args)
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
    }
}

func (h *CICDHandler) triggerWorkflow(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    ref := "main"
    if refValue, exists := args["ref"]; exists {
        if refStr, ok := refValue.(string); ok {
            ref = refStr
        }
    }

    var inputs map[string]interface{}
    if inputsValue, exists := args["inputs"]; exists {
        if inputsStr, ok := inputsValue.(string); ok {
            json.Unmarshal([]byte(inputsStr), &inputs)
        }
    }

    payload := map[string]interface{}{
        "ref":    ref,
        "inputs": inputs,
    }

    payloadBytes, _ := json.Marshal(payload)

    url := fmt.Sprintf("https://api.github.com/repos/%s/actions/workflows/%s/dispatches",
        h.integration.config.Repository,
        h.integration.config.WorkflowFile)

    req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(payloadBytes))
    if err != nil {
        return nil, mcp.NewMCPError("request_failed", "Failed to create request", err.Error())
    }

    req.Header.Set("Authorization", "token "+h.integration.config.Token)
    req.Header.Set("Content-Type", "application/json")

    resp, err := h.integration.client.Do(req)
    if err != nil {
        return nil, mcp.NewMCPError("workflow_trigger_failed", "Failed to trigger workflow", err.Error())
    }
    defer resp.Body.Close()

    return map[string]interface{}{
        "triggered":   resp.StatusCode == 204,
        "status_code": resp.StatusCode,
        "ref":         ref,
        "repository":  h.integration.config.Repository,
    }, nil
}
```

This comprehensive integration guide provides patterns and examples for integrating ProperMCP with various systems, services, and cloud platforms. Each integration pattern includes practical code examples and best practices for production use.
```

This integration guide provides comprehensive patterns for integrating ProperMCP with various systems and frameworks. Each pattern includes practical examples and best practices for production use.
