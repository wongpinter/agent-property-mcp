# ProperMCP API Documentation

This document provides comprehensive API documentation for the ProperMCP framework.

## Table of Contents

- [Server API](#server-api)
- [Tool API](#tool-api)
- [Prompt API](#prompt-api)
- [Transport API](#transport-api)
- [Error Handling](#error-handling)
- [HTTP Endpoints](#http-endpoints)

## Server API

### Server Creation

```go
func NewServer(name, version string, options ...ServerOption) *Server
```

Creates a new MCP server with the specified name and version.

**Parameters:**
- `name`: Server name
- `version`: Server version
- `options`: Configuration options

**Server Options:**
```go
server.WithToolCapabilities(true)           // Enable tool support
server.WithPromptCapabilities(true)         // Enable prompt support
server.WithResourceCapabilities(true)       // Enable resource support
server.WithHost("localhost")                // Set host
server.WithPort(8080)                       // Set port
server.WithCORS(true)                       // Enable CORS
server.WithTimeout(30*time.Second)          // Set timeout
```

### Server Methods

#### RegisterTool
```go
func (s *Server) RegisterTool(tool Tool, handler ToolHandler) error
```

Registers a tool with its handler.

#### RegisterPrompt
```go
func (s *Server) RegisterPrompt(prompt Prompt, handler PromptHandler) error
```

Registers a prompt with its handler.

#### Start
```go
func (s *Server) Start(addr string) error
```

Starts the server on the specified address.

#### Stop
```go
func (s *Server) Stop(ctx context.Context) error
```

Gracefully stops the server.

## Tool API

### Tool Interface

```go
type Tool interface {
    Name() string
    Description() string
    Operations() []Operation
}
```

### Operation Structure

```go
type Operation struct {
    Name        string          `json:"name"`
    Description string          `json:"description"`
    Parameters  []ToolParameter `json:"parameters"`
}
```

### Tool Parameters

```go
// String parameter
mcp.WithStringParameter(name string, required bool, description string, allowedValues ...string)

// Number parameter
mcp.WithNumberParameter(name string, required bool, description string)

// Boolean parameter
mcp.WithBooleanParameter(name string, required bool, description string)

// Array parameter
mcp.WithArrayParameter(name string, required bool, description string, itemType string)

// Object parameter
mcp.WithObjectParameter(name string, required bool, description string, properties map[string]interface{})
```

### Tool Handler Interface

```go
type ToolHandler interface {
    Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error)
}
```

### Example Tool Implementation

```go
type CalculatorTool struct {
    name        string
    description string
    operations  []mcp.Operation
}

func NewCalculatorTool() *CalculatorTool {
    return &CalculatorTool{
        name:        "calculator",
        description: "Mathematical operations",
        operations: []mcp.Operation{
            {
                Name:        "add",
                Description: "Add two numbers",
                Parameters: []mcp.ToolParameter{
                    mcp.WithNumberParameter("a", true, "First number"),
                    mcp.WithNumberParameter("b", true, "Second number"),
                },
            },
            {
                Name:        "multiply",
                Description: "Multiply two numbers",
                Parameters: []mcp.ToolParameter{
                    mcp.WithNumberParameter("a", true, "First number"),
                    mcp.WithNumberParameter("b", true, "Second number"),
                },
            },
        },
    }
}

func (t *CalculatorTool) Name() string {
    return t.name
}

func (t *CalculatorTool) Description() string {
    return t.description
}

func (t *CalculatorTool) Operations() []mcp.Operation {
    return t.operations
}

type CalculatorHandler struct{}

func (h *CalculatorHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "add":
        a, err := getNumber(args, "a")
        if err != nil {
            return nil, err
        }
        b, err := getNumber(args, "b")
        if err != nil {
            return nil, err
        }
        return map[string]interface{}{
            "result": a + b,
            "operation": "addition",
        }, nil
    case "multiply":
        a, err := getNumber(args, "a")
        if err != nil {
            return nil, err
        }
        b, err := getNumber(args, "b")
        if err != nil {
            return nil, err
        }
        return map[string]interface{}{
            "result": a * b,
            "operation": "multiplication",
        }, nil
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "unknown operation", operation)
    }
}

func getNumber(args map[string]interface{}, key string) (float64, error) {
    value, exists := args[key]
    if !exists {
        return 0, mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "missing parameter", key)
    }
    
    switch v := value.(type) {
    case float64:
        return v, nil
    case int:
        return float64(v), nil
    default:
        return 0, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "parameter must be a number", key)
    }
}
```

## Prompt API

### Prompt Interface

```go
type Prompt interface {
    Name() string
    Description() string
    Arguments() []PromptParameter
}
```

### Prompt Parameter

```go
type PromptParameter struct {
    Name        string   `json:"name"`
    Type        string   `json:"type"`
    Description string   `json:"description"`
    Required    bool     `json:"required"`
    AllowedValues []string `json:"allowed_values,omitempty"`
}

func NewPromptParameter(name, paramType, description string, required bool, allowedValues ...string) PromptParameter
```

### Prompt Handler Interface

```go
type PromptHandler interface {
    Handle(ctx context.Context, args map[string]interface{}) (string, error)
}
```

### Example Prompt Implementation

```go
type TextAnalysisPrompt struct {
    name        string
    description string
    arguments   []mcp.PromptParameter
}

func NewTextAnalysisPrompt() *TextAnalysisPrompt {
    return &TextAnalysisPrompt{
        name:        "text_analysis",
        description: "Analyze text for sentiment, keywords, and summary",
        arguments: []mcp.PromptParameter{
            mcp.NewPromptParameter("text", "string", "Text to analyze", true),
            mcp.NewPromptParameter("analysis_type", "string", "Type of analysis", true, "sentiment", "keywords", "summary", "all"),
            mcp.NewPromptParameter("language", "string", "Text language", false, "en", "es", "fr", "de"),
        },
    }
}

func (p *TextAnalysisPrompt) Name() string {
    return p.name
}

func (p *TextAnalysisPrompt) Description() string {
    return p.description
}

func (p *TextAnalysisPrompt) Arguments() []mcp.PromptParameter {
    return p.arguments
}

type TextAnalysisHandler struct{}

func (h *TextAnalysisHandler) Handle(ctx context.Context, args map[string]interface{}) (string, error) {
    text, err := getString(args, "text")
    if err != nil {
        return "", err
    }
    
    analysisType := getStringDefault(args, "analysis_type", "all")
    language := getStringDefault(args, "language", "en")
    
    // Perform analysis based on type
    result := fmt.Sprintf("Analysis of text (%s) in %s language:\n", analysisType, language)
    
    switch analysisType {
    case "sentiment":
        result += "Sentiment: Positive (0.8/1.0)"
    case "keywords":
        result += "Keywords: technology, innovation, future"
    case "summary":
        result += "Summary: The text discusses technological innovations and their impact on the future."
    case "all":
        result += "Sentiment: Positive (0.8/1.0)\n"
        result += "Keywords: technology, innovation, future\n"
        result += "Summary: The text discusses technological innovations and their impact on the future."
    }
    
    return result, nil
}

func getString(args map[string]interface{}, key string) (string, error) {
    value, exists := args[key]
    if !exists {
        return "", mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "missing parameter", key)
    }
    
    str, ok := value.(string)
    if !ok {
        return "", mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "parameter must be a string", key)
    }
    
    return str, nil
}

func getStringDefault(args map[string]interface{}, key, defaultValue string) string {
    if value, exists := args[key]; exists {
        if str, ok := value.(string); ok {
            return str
        }
    }
    return defaultValue
}
```

## Transport API

### Transport Interface

```go
type Transport interface {
    Start(ctx context.Context) error
    Stop(ctx context.Context) error
    Send(ctx context.Context, message *Message) error
    Receive() <-chan *Message
    Type() TransportType
    IsConnected() bool
}
```

### Transport Types

```go
const (
    TransportHTTP  TransportType = "http"
    TransportStdio TransportType = "stdio"
    TransportSSE   TransportType = "sse"
)
```

### Message Structure

```go
type Message struct {
    ID     string                 `json:"id,omitempty"`
    Method string                 `json:"method"`
    Params map[string]interface{} `json:"params,omitempty"`
    Result interface{}            `json:"result,omitempty"`
    Error  *mcp.MCPError         `json:"error,omitempty"`
}
```

### Transport Configuration

#### HTTP Transport
```go
type HTTPConfig struct {
    Host    string        `json:"host"`
    Port    int           `json:"port"`
    Timeout time.Duration `json:"timeout"`
    CORS    bool          `json:"cors"`
}

func DefaultHTTPConfig() HTTPConfig
```

#### stdio Transport
```go
type StdioConfig struct {
    UseStderr     bool `json:"use_stderr"`
    BufferSize    int  `json:"buffer_size"`
    LineDelimited bool `json:"line_delimited"`
}

func DefaultStdioConfig() StdioConfig
```

#### SSE Transport
```go
type SSEConfig struct {
    Host              string        `json:"host"`
    Port              int           `json:"port"`
    Path              string        `json:"path"`
    AllowOrigin       string        `json:"allow_origin"`
    AllowCredentials  bool          `json:"allow_credentials"`
    KeepAliveInterval time.Duration `json:"keep_alive_interval"`
    ClientTimeout     time.Duration `json:"client_timeout"`
    MessageBufferSize int           `json:"message_buffer_size"`
}

func DefaultSSEConfig() SSEConfig
```

## Error Handling

### MCP Error Structure

```go
type MCPError struct {
    Code    string      `json:"code"`
    Message string      `json:"message"`
    Data    interface{} `json:"data,omitempty"`
}

func NewMCPError(code, message string, data ...interface{}) *MCPError
```

### Standard Error Codes

```go
const (
    ErrorCodeInvalidRequest     = "invalid_request"
    ErrorCodeMethodNotFound     = "method_not_found"
    ErrorCodeInvalidParameter   = "invalid_parameter"
    ErrorCodeMissingParameter   = "missing_parameter"
    ErrorCodeToolNotFound       = "tool_not_found"
    ErrorCodePromptNotFound     = "prompt_not_found"
    ErrorCodeResourceNotFound   = "resource_not_found"
    ErrorCodeOperationNotFound  = "operation_not_found"
    ErrorCodeInternalError      = "internal_error"
    ErrorCodeTimeout            = "timeout"
    ErrorCodeUnauthorized       = "unauthorized"
    ErrorCodeForbidden          = "forbidden"
)
```

## HTTP Endpoints

### Server Status
```
GET /mcp/status
```

**Response:**
```json
{
    "name": "My MCP Server",
    "version": "1.0.0",
    "capabilities": {
        "tools": true,
        "prompts": true,
        "resources": false
    },
    "status": "running",
    "uptime": "2h30m15s"
}
```

### List Tools
```
GET /mcp/tools
```

**Response:**
```json
{
    "tools": [
        {
            "name": "calculator",
            "description": "Mathematical operations",
            "operations": [
                {
                    "name": "add",
                    "description": "Add two numbers",
                    "parameters": [
                        {
                            "name": "a",
                            "type": "number",
                            "required": true,
                            "description": "First number"
                        },
                        {
                            "name": "b",
                            "type": "number",
                            "required": true,
                            "description": "Second number"
                        }
                    ]
                }
            ]
        }
    ]
}
```

### Invoke Tool
```
POST /mcp/tools/invoke
```

**Request:**
```json
{
    "tool_name": "calculator",
    "operation_name": "add",
    "arguments": {
        "a": 5,
        "b": 3
    }
}
```

**Response:**
```json
{
    "success": true,
    "result": {
        "result": 8,
        "operation": "addition"
    },
    "execution_time": "2ms"
}
```

### List Prompts
```
GET /mcp/prompts
```

**Response:**
```json
{
    "prompts": [
        {
            "name": "text_analysis",
            "description": "Analyze text for sentiment, keywords, and summary",
            "arguments": [
                {
                    "name": "text",
                    "type": "string",
                    "required": true,
                    "description": "Text to analyze"
                },
                {
                    "name": "analysis_type",
                    "type": "string",
                    "required": true,
                    "description": "Type of analysis",
                    "allowed_values": ["sentiment", "keywords", "summary", "all"]
                }
            ]
        }
    ]
}
```

### Invoke Prompt
```
POST /mcp/prompts/invoke
```

**Request:**
```json
{
    "prompt_name": "text_analysis",
    "arguments": {
        "text": "Technology is revolutionizing our world.",
        "analysis_type": "sentiment"
    }
}
```

**Response:**
```json
{
    "success": true,
    "result": "Sentiment: Positive (0.8/1.0)",
    "execution_time": "15ms"
}
```

### Error Response Format

```json
{
    "success": false,
    "error": {
        "code": "invalid_parameter",
        "message": "Parameter 'a' must be a number",
        "data": {
            "parameter": "a",
            "received_type": "string",
            "expected_type": "number"
        }
    }
}
```

## Advanced Usage Patterns

### Middleware Integration

```go
// Authentication middleware
func AuthMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        token := r.Header.Get("Authorization")
        if token == "" {
            http.Error(w, "Missing authorization", http.StatusUnauthorized)
            return
        }

        // Validate token and add user context
        ctx := context.WithValue(r.Context(), "user_id", "user123")
        next.ServeHTTP(w, r.WithContext(ctx))
    })
}

// Rate limiting middleware
func RateLimitMiddleware(rps int) func(http.Handler) http.Handler {
    limiter := rate.NewLimiter(rate.Limit(rps), rps*2)

    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            if !limiter.Allow() {
                http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
                return
            }
            next.ServeHTTP(w, r)
        })
    }
}
```

### Custom Tool Registration

```go
// Register tool with custom configuration
func RegisterAdvancedTool(s *server.Server) error {
    tool := &AdvancedTool{
        name: "advanced_processor",
        config: ToolConfig{
            Timeout:     30 * time.Second,
            MaxRetries:  3,
            CacheEnabled: true,
        },
    }

    handler := &AdvancedHandler{
        cache:    NewCache(5 * time.Minute),
        metrics:  NewMetrics(),
        logger:   log.New(os.Stdout, "[ADVANCED] ", log.LstdFlags),
    }

    return s.RegisterTool(tool, handler)
}
```

### Batch Operations

```go
// Batch tool invocation
type BatchRequest struct {
    Operations []ToolInvocation `json:"operations"`
    Parallel   bool             `json:"parallel"`
}

type ToolInvocation struct {
    ToolName      string                 `json:"tool_name"`
    OperationName string                 `json:"operation_name"`
    Arguments     map[string]interface{} `json:"arguments"`
    ID            string                 `json:"id,omitempty"`
}

func (s *Server) HandleBatchRequest(w http.ResponseWriter, r *http.Request) {
    var req BatchRequest
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request", http.StatusBadRequest)
        return
    }

    var results []BatchResult

    if req.Parallel {
        results = s.executeBatchParallel(r.Context(), req.Operations)
    } else {
        results = s.executeBatchSequential(r.Context(), req.Operations)
    }

    response := map[string]interface{}{
        "success": true,
        "results": results,
    }

    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(response)
}
```

### WebSocket Support

```go
// WebSocket handler for real-time tool execution
func (s *Server) HandleWebSocket(w http.ResponseWriter, r *http.Request) {
    upgrader := websocket.Upgrader{
        CheckOrigin: func(r *http.Request) bool {
            return true // Configure CORS as needed
        },
    }

    conn, err := upgrader.Upgrade(w, r, nil)
    if err != nil {
        log.Printf("WebSocket upgrade failed: %v", err)
        return
    }
    defer conn.Close()

    for {
        var request ToolInvocation
        if err := conn.ReadJSON(&request); err != nil {
            log.Printf("WebSocket read error: %v", err)
            break
        }

        result, err := s.executeTool(r.Context(), request)

        response := map[string]interface{}{
            "id":      request.ID,
            "success": err == nil,
        }

        if err != nil {
            response["error"] = err.Error()
        } else {
            response["result"] = result
        }

        if err := conn.WriteJSON(response); err != nil {
            log.Printf("WebSocket write error: %v", err)
            break
        }
    }
}
```

### Server-Sent Events (SSE)

```go
// SSE endpoint for streaming tool results
func (s *Server) HandleSSE(w http.ResponseWriter, r *http.Request) {
    w.Header().Set("Content-Type", "text/event-stream")
    w.Header().Set("Cache-Control", "no-cache")
    w.Header().Set("Connection", "keep-alive")
    w.Header().Set("Access-Control-Allow-Origin", "*")

    flusher, ok := w.(http.Flusher)
    if !ok {
        http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
        return
    }

    // Send initial connection event
    fmt.Fprintf(w, "data: {\"type\":\"connected\",\"timestamp\":%d}\n\n", time.Now().Unix())
    flusher.Flush()

    // Subscribe to tool execution events
    eventChan := s.SubscribeToEvents(r.Context())

    for {
        select {
        case event := <-eventChan:
            data, _ := json.Marshal(event)
            fmt.Fprintf(w, "data: %s\n\n", data)
            flusher.Flush()

        case <-r.Context().Done():
            return
        }
    }
}
```

## Performance Optimization

### Connection Pooling

```go
// Database connection pool configuration
func setupDatabasePool() *sql.DB {
    db, err := sql.Open("postgres", connectionString)
    if err != nil {
        log.Fatal(err)
    }

    // Configure connection pool
    db.SetMaxOpenConns(25)
    db.SetMaxIdleConns(25)
    db.SetConnMaxLifetime(5 * time.Minute)
    db.SetConnMaxIdleTime(1 * time.Minute)

    return db
}
```

### Caching Strategies

```go
// Redis-based caching for tool results
type CachedToolHandler struct {
    handler ToolHandler
    cache   *redis.Client
    ttl     time.Duration
}

func (h *CachedToolHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    // Generate cache key
    key := h.generateCacheKey(operation, args)

    // Try to get from cache
    if cached, err := h.cache.Get(ctx, key).Result(); err == nil {
        var result interface{}
        if err := json.Unmarshal([]byte(cached), &result); err == nil {
            return result, nil
        }
    }

    // Execute tool
    result, err := h.handler.Handle(ctx, operation, args)
    if err != nil {
        return nil, err
    }

    // Cache the result
    if data, err := json.Marshal(result); err == nil {
        h.cache.Set(ctx, key, data, h.ttl)
    }

    return result, nil
}
```

### Metrics and Monitoring

```go
// Prometheus metrics integration
var (
    toolInvocations = prometheus.NewCounterVec(
        prometheus.CounterOpts{
            Name: "mcp_tool_invocations_total",
            Help: "Total number of tool invocations",
        },
        []string{"tool", "operation", "status"},
    )

    toolDuration = prometheus.NewHistogramVec(
        prometheus.HistogramOpts{
            Name: "mcp_tool_duration_seconds",
            Help: "Duration of tool invocations",
        },
        []string{"tool", "operation"},
    )
)

func init() {
    prometheus.MustRegister(toolInvocations, toolDuration)
}

// Metrics middleware
func MetricsMiddleware(toolName string) func(ToolHandler) ToolHandler {
    return func(next ToolHandler) ToolHandler {
        return ToolHandlerFunc(func(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
            start := time.Now()

            result, err := next.Handle(ctx, operation, args)

            duration := time.Since(start)
            status := "success"
            if err != nil {
                status = "error"
            }

            toolInvocations.WithLabelValues(toolName, operation, status).Inc()
            toolDuration.WithLabelValues(toolName, operation).Observe(duration.Seconds())

            return result, err
        })
    }
}
```

This comprehensive API documentation provides everything needed to understand, implement, and optimize ProperMCP applications.
