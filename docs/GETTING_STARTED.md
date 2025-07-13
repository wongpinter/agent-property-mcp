# Getting Started with ProperMCP

This guide will help you get up and running with ProperMCP quickly, from basic setup to building your first MCP-powered application.

## Table of Contents

- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Your First MCP Server](#your-first-mcp-server)
- [Understanding Core Concepts](#understanding-core-concepts)
- [Building Tools](#building-tools)
- [Working with Prompts](#working-with-prompts)
- [Transport Protocols](#transport-protocols)
- [Testing Your Server](#testing-your-server)
- [Next Steps](#next-steps)

## Prerequisites

- Go 1.21 or later
- Basic understanding of Go programming
- Familiarity with HTTP/REST APIs (helpful but not required)

## Installation

### 1. Create a New Go Project

```bash
mkdir my-mcp-app
cd my-mcp-app
go mod init my-mcp-app
```

### 2. Install ProperMCP

```bash
go get repo.nusatek.id/sugeng/propermcp
```

### 3. Verify Installation

Create a simple test file to verify the installation:

```go
// main.go
package main

import (
    "fmt"
    "repo.nusatek.id/sugeng/propermcp/pkg/server"
)

func main() {
    s := server.NewServer("Test Server", "1.0.0")
    fmt.Printf("MCP Server created: %s v%s\n", s.Name(), s.Version())
}
```

Run it:
```bash
go run main.go
```

You should see: `MCP Server created: Test Server v1.0.0`

## Your First MCP Server

Let's build a simple calculator server to understand the basics.

### Step 1: Define Your Tool

```go
// calculator.go
package main

import (
    "context"
    "repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

// CalculatorTool defines the calculator tool structure
type CalculatorTool struct {
    name        string
    description string
    operations  []mcp.Operation
}

// NewCalculatorTool creates a new calculator tool
func NewCalculatorTool() *CalculatorTool {
    return &CalculatorTool{
        name:        "calculator",
        description: "Basic mathematical operations",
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
                Name:        "subtract",
                Description: "Subtract two numbers",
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
            {
                Name:        "divide",
                Description: "Divide two numbers",
                Parameters: []mcp.ToolParameter{
                    mcp.WithNumberParameter("a", true, "Dividend"),
                    mcp.WithNumberParameter("b", true, "Divisor"),
                },
            },
        },
    }
}

// Implement the Tool interface
func (t *CalculatorTool) Name() string {
    return t.name
}

func (t *CalculatorTool) Description() string {
    return t.description
}

func (t *CalculatorTool) Operations() []mcp.Operation {
    return t.operations
}
```

### Step 2: Implement the Tool Handler

```go
// calculator_handler.go
package main

import (
    "context"
    "fmt"
    "repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

// CalculatorHandler implements the business logic for calculator operations
type CalculatorHandler struct{}

// NewCalculatorHandler creates a new calculator handler
func NewCalculatorHandler() *CalculatorHandler {
    return &CalculatorHandler{}
}

// Handle processes calculator operations
func (h *CalculatorHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    // Extract numbers from arguments
    a, err := getNumber(args, "a")
    if err != nil {
        return nil, err
    }
    
    b, err := getNumber(args, "b")
    if err != nil {
        return nil, err
    }
    
    // Perform the requested operation
    switch operation {
    case "add":
        result := a + b
        return map[string]interface{}{
            "result":    result,
            "operation": "addition",
            "operands":  []float64{a, b},
        }, nil
        
    case "subtract":
        result := a - b
        return map[string]interface{}{
            "result":    result,
            "operation": "subtraction",
            "operands":  []float64{a, b},
        }, nil
        
    case "multiply":
        result := a * b
        return map[string]interface{}{
            "result":    result,
            "operation": "multiplication",
            "operands":  []float64{a, b},
        }, nil
        
    case "divide":
        if b == 0 {
            return nil, mcp.NewMCPError("division_by_zero", "Cannot divide by zero")
        }
        result := a / b
        return map[string]interface{}{
            "result":    result,
            "operation": "division",
            "operands":  []float64{a, b},
        }, nil
        
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
    }
}

// Helper function to extract and validate numbers from arguments
func getNumber(args map[string]interface{}, key string) (float64, error) {
    value, exists := args[key]
    if !exists {
        return 0, mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "Missing parameter", key)
    }
    
    switch v := value.(type) {
    case float64:
        return v, nil
    case int:
        return float64(v), nil
    case int64:
        return float64(v), nil
    default:
        return 0, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Parameter must be a number", key)
    }
}
```

### Step 3: Create the Server

```go
// main.go
package main

import (
    "log"
    "repo.nusatek.id/sugeng/propermcp/pkg/server"
)

func main() {
    // Create the MCP server
    s := server.NewServer("Calculator MCP Server", "1.0.0",
        server.WithToolCapabilities(true),
        server.WithHost("localhost"),
        server.WithPort(8080),
    )
    
    // Create and register the calculator tool
    calculatorTool := NewCalculatorTool()
    calculatorHandler := NewCalculatorHandler()
    
    if err := s.RegisterTool(calculatorTool, calculatorHandler); err != nil {
        log.Fatalf("Failed to register calculator tool: %v", err)
    }
    
    // Start the server
    log.Println("Starting Calculator MCP Server on :8080")
    log.Println("Available endpoints:")
    log.Println("  GET  /mcp/status")
    log.Println("  GET  /mcp/tools")
    log.Println("  POST /mcp/tools/invoke")
    
    if err := s.Start(":8080"); err != nil {
        log.Fatalf("Failed to start server: %v", err)
    }
}
```

### Step 4: Run Your Server

```bash
go run *.go
```

You should see:
```
Starting Calculator MCP Server on :8080
Available endpoints:
  GET  /mcp/status
  GET  /mcp/tools
  POST /mcp/tools/invoke
```

## Understanding Core Concepts

### Tools
Tools are self-contained functional units that perform specific operations. Each tool:
- Has a unique name and description
- Defines one or more operations
- Specifies parameters for each operation
- Is handled by a ToolHandler implementation

### Operations
Operations are specific functions within a tool:
- Each operation has a name and description
- Parameters define what inputs the operation expects
- Parameters can be required or optional
- Parameters have types (string, number, boolean, array, object)

### Handlers
Handlers contain the business logic:
- Implement the `ToolHandler` interface
- Receive operation name and arguments
- Return results or errors
- Can access context for request-scoped data

### Parameters
ProperMCP provides helper functions for common parameter types:
```go
mcp.WithStringParameter("name", true, "Description", "allowed", "values")
mcp.WithNumberParameter("count", true, "Description")
mcp.WithBooleanParameter("enabled", false, "Description")
mcp.WithArrayParameter("items", false, "Description", "string")
mcp.WithObjectParameter("config", false, "Description", nil)
```

## Building Tools

### Best Practices for Tool Design

1. **Single Responsibility**: Each tool should have a focused purpose
2. **Clear Naming**: Use descriptive names for tools and operations
3. **Comprehensive Parameters**: Define all required and optional parameters
4. **Validation**: Always validate input parameters
5. **Error Handling**: Provide meaningful error messages

### Example: File Operations Tool

```go
type FileOperationsTool struct {
    name        string
    description string
    operations  []mcp.Operation
}

func NewFileOperationsTool() *FileOperationsTool {
    return &FileOperationsTool{
        name:        "file_operations",
        description: "File system operations",
        operations: []mcp.Operation{
            {
                Name:        "read_file",
                Description: "Read contents of a file",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("path", true, "File path to read"),
                    mcp.WithStringParameter("encoding", false, "File encoding", "utf-8", "ascii"),
                },
            },
            {
                Name:        "write_file",
                Description: "Write content to a file",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("path", true, "File path to write"),
                    mcp.WithStringParameter("content", true, "Content to write"),
                    mcp.WithBooleanParameter("append", false, "Append to file instead of overwriting"),
                },
            },
            {
                Name:        "list_directory",
                Description: "List contents of a directory",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("path", true, "Directory path"),
                    mcp.WithBooleanParameter("recursive", false, "List recursively"),
                },
            },
        },
    }
}
```

## Working with Prompts

Prompts are lightweight components for structured data retrieval:

```go
type TextAnalysisPrompt struct {
    name        string
    description string
    arguments   []mcp.PromptParameter
}

func NewTextAnalysisPrompt() *TextAnalysisPrompt {
    return &TextAnalysisPrompt{
        name:        "text_analysis",
        description: "Analyze text for various properties",
        arguments: []mcp.PromptParameter{
            mcp.NewPromptParameter("text", "string", "Text to analyze", true),
            mcp.NewPromptParameter("analysis_type", "string", "Type of analysis", true, "sentiment", "keywords", "summary"),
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

// Prompt Handler
type TextAnalysisHandler struct{}

func (h *TextAnalysisHandler) Handle(ctx context.Context, args map[string]interface{}) (string, error) {
    text := args["text"].(string)
    analysisType := args["analysis_type"].(string)
    
    switch analysisType {
    case "sentiment":
        return fmt.Sprintf("Sentiment analysis of '%s': Positive", text), nil
    case "keywords":
        return fmt.Sprintf("Keywords in '%s': technology, innovation", text), nil
    case "summary":
        return fmt.Sprintf("Summary of '%s': Brief overview of the content", text), nil
    default:
        return "", fmt.Errorf("unknown analysis type: %s", analysisType)
    }
}
```

Register the prompt:
```go
textPrompt := NewTextAnalysisPrompt()
textHandler := &TextAnalysisHandler{}
s.RegisterPrompt(textPrompt, textHandler)
```

## Transport Protocols

ProperMCP supports multiple transport protocols:

### HTTP (Default)
```go
s := server.NewServer("My Server", "1.0.0",
    server.WithHost("localhost"),
    server.WithPort(8080),
)
```

### stdio (Command Line)
```go
import "repo.nusatek.id/sugeng/propermcp/pkg/transport"

stdioConfig := transport.DefaultStdioConfig()
stdioServer := transport.NewStdioServer(handler, stdioConfig)
stdioServer.Start(ctx)
```

### SSE (Server-Sent Events)
```go
sseConfig := transport.DefaultSSEConfig()
sseConfig.Port = 8080
sseServer := transport.NewSSEServer(handler, sseConfig)
sseServer.Start(ctx)
```

## Testing Your Server

### 1. Check Server Status
```bash
curl http://localhost:8080/mcp/status
```

Expected response:
```json
{
    "name": "Calculator MCP Server",
    "version": "1.0.0",
    "capabilities": {
        "tools": true,
        "prompts": false,
        "resources": false
    },
    "status": "running"
}
```

### 2. List Available Tools
```bash
curl http://localhost:8080/mcp/tools
```

### 3. Invoke a Tool
```bash
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "calculator",
    "operation_name": "add",
    "arguments": {
      "a": 10,
      "b": 5
    }
  }'
```

Expected response:
```json
{
    "success": true,
    "result": {
        "result": 15,
        "operation": "addition",
        "operands": [10, 5]
    },
    "execution_time": "1ms"
}
```

### 4. Test Error Handling
```bash
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "calculator",
    "operation_name": "divide",
    "arguments": {
      "a": 10,
      "b": 0
    }
  }'
```

Expected response:
```json
{
    "success": false,
    "error": {
        "code": "division_by_zero",
        "message": "Cannot divide by zero"
    }
}
```

## Next Steps

Now that you have a basic MCP server running, you can:

1. **Explore Examples**: Check out the [examples directory](../examples/) for more complex implementations
2. **Add More Tools**: Create additional tools for your specific use case
3. **Implement Prompts**: Add prompt capabilities to your server
4. **Try Different Transports**: Experiment with stdio and SSE protocols
5. **Add Authentication**: Implement security for production use
6. **Build Workflows**: Create complex multi-step business processes
7. **Read the API Documentation**: Dive deeper into the [API documentation](API.md)
8. **Integration Patterns**: Learn about [integration patterns](INTEGRATION.md)

### Recommended Learning Path

1. **Basic Tools** → Start with simple tools like the calculator
2. **Parameter Validation** → Learn proper input validation
3. **Error Handling** → Implement comprehensive error handling
4. **Prompts** → Add prompt capabilities
5. **Complex Workflows** → Build multi-step processes
6. **Transport Protocols** → Experiment with different communication methods
7. **Production Deployment** → Add authentication, monitoring, and scaling

### Common Patterns

- **CRUD Operations**: Create, Read, Update, Delete patterns
- **External API Integration**: Calling third-party services
- **Database Operations**: Working with databases
- **File Processing**: File upload, processing, and management
- **Business Workflows**: Multi-step business processes

### Getting Help

- **Documentation**: [docs/](../docs/)
- **Examples**: [examples/](../examples/)
- **API Reference**: [API.md](API.md)
- **Integration Guide**: [INTEGRATION.md](INTEGRATION.md)

## 🔧 Advanced Getting Started

### Building Your First Production Tool

Let's create a more realistic example - a user management tool:

```go
// user_tool.go
package main

import (
    "context"
    "fmt"
    "time"
    "crypto/rand"
    "encoding/hex"

    "repo.nusatek.id/sugeng/propermcp/pkg/mcp"
    "repo.nusatek.id/sugeng/propermcp/pkg/server"
)

type User struct {
    ID        string    `json:"id"`
    Name      string    `json:"name"`
    Email     string    `json:"email"`
    CreatedAt time.Time `json:"created_at"`
    Active    bool      `json:"active"`
}

type UserTool struct {
    name        string
    description string
    operations  []mcp.Operation
}

func NewUserTool() *UserTool {
    return &UserTool{
        name:        "user_management",
        description: "User management operations with validation and business logic",
        operations: []mcp.Operation{
            {
                Name:        "create_user",
                Description: "Create a new user with validation",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("name", true, "User's full name (2-50 characters)"),
                    mcp.WithStringParameter("email", true, "User's email address"),
                    mcp.WithBooleanParameter("send_welcome", false, "Send welcome email (default: true)"),
                },
            },
            {
                Name:        "get_user",
                Description: "Retrieve user by ID or email",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("identifier", true, "User ID or email address"),
                    mcp.WithStringParameter("type", false, "Identifier type", "id", "email"),
                },
            },
            {
                Name:        "update_user",
                Description: "Update user information",
                Parameters: []mcp.ToolParameter{
                    mcp.WithStringParameter("user_id", true, "User ID to update"),
                    mcp.WithStringParameter("name", false, "New name"),
                    mcp.WithStringParameter("email", false, "New email"),
                    mcp.WithBooleanParameter("active", false, "Active status"),
                },
            },
            {
                Name:        "list_users",
                Description: "List users with pagination and filtering",
                Parameters: []mcp.ToolParameter{
                    mcp.WithNumberParameter("page", false, "Page number (default: 1)"),
                    mcp.WithNumberParameter("limit", false, "Items per page (default: 10, max: 100)"),
                    mcp.WithBooleanParameter("active_only", false, "Show only active users"),
                    mcp.WithStringParameter("search", false, "Search term for name or email"),
                },
            },
        },
    }
}

func (t *UserTool) Name() string { return t.name }
func (t *UserTool) Description() string { return t.description }
func (t *UserTool) Operations() []mcp.Operation { return t.operations }

type UserHandler struct {
    users map[string]*User // In production, this would be a database
}

func NewUserHandler() *UserHandler {
    return &UserHandler{
        users: make(map[string]*User),
    }
}

func (h *UserHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    switch operation {
    case "create_user":
        return h.createUser(ctx, args)
    case "get_user":
        return h.getUser(ctx, args)
    case "update_user":
        return h.updateUser(ctx, args)
    case "list_users":
        return h.listUsers(ctx, args)
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
    }
}

func (h *UserHandler) createUser(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    // Validate required parameters
    name, err := getString(args, "name")
    if err != nil {
        return nil, err
    }

    email, err := getString(args, "email")
    if err != nil {
        return nil, err
    }

    // Business logic validation
    if len(name) < 2 || len(name) > 50 {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Name must be 2-50 characters", map[string]interface{}{
            "parameter": "name",
            "length": len(name),
            "min": 2,
            "max": 50,
        })
    }

    if !isValidEmail(email) {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid email format", map[string]interface{}{
            "parameter": "email",
            "value": email,
        })
    }

    // Check for duplicate email
    for _, user := range h.users {
        if user.Email == email {
            return nil, mcp.NewMCPError("duplicate_email", "Email already exists", email)
        }
    }

    // Create user
    user := &User{
        ID:        generateID(),
        Name:      name,
        Email:     email,
        CreatedAt: time.Now(),
        Active:    true,
    }

    h.users[user.ID] = user

    // Optional welcome email
    sendWelcome := getBooleanDefault(args, "send_welcome", true)
    if sendWelcome {
        // In production, this would send an actual email
        fmt.Printf("Welcome email sent to %s\n", email)
    }

    return map[string]interface{}{
        "user": user,
        "message": "User created successfully",
        "welcome_sent": sendWelcome,
    }, nil
}

func (h *UserHandler) getUser(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    identifier, err := getString(args, "identifier")
    if err != nil {
        return nil, err
    }

    identifierType := getStringDefault(args, "type", "id")

    var user *User
    switch identifierType {
    case "id":
        user = h.users[identifier]
    case "email":
        for _, u := range h.users {
            if u.Email == identifier {
                user = u
                break
            }
        }
    default:
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid identifier type", identifierType)
    }

    if user == nil {
        return nil, mcp.NewMCPError("user_not_found", "User not found", map[string]interface{}{
            "identifier": identifier,
            "type": identifierType,
        })
    }

    return map[string]interface{}{
        "user": user,
        "found_by": identifierType,
    }, nil
}

func (h *UserHandler) updateUser(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    userID, err := getString(args, "user_id")
    if err != nil {
        return nil, err
    }

    user := h.users[userID]
    if user == nil {
        return nil, mcp.NewMCPError("user_not_found", "User not found", userID)
    }

    updated := false
    changes := make(map[string]interface{})

    // Update name if provided
    if name, exists := args["name"]; exists {
        if nameStr, ok := name.(string); ok && len(nameStr) >= 2 && len(nameStr) <= 50 {
            changes["name"] = map[string]interface{}{"from": user.Name, "to": nameStr}
            user.Name = nameStr
            updated = true
        } else {
            return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid name", name)
        }
    }

    // Update email if provided
    if email, exists := args["email"]; exists {
        if emailStr, ok := email.(string); ok && isValidEmail(emailStr) {
            // Check for duplicate
            for id, u := range h.users {
                if id != userID && u.Email == emailStr {
                    return nil, mcp.NewMCPError("duplicate_email", "Email already exists", emailStr)
                }
            }
            changes["email"] = map[string]interface{}{"from": user.Email, "to": emailStr}
            user.Email = emailStr
            updated = true
        } else {
            return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid email", email)
        }
    }

    // Update active status if provided
    if active, exists := args["active"]; exists {
        if activeBool, ok := active.(bool); ok {
            changes["active"] = map[string]interface{}{"from": user.Active, "to": activeBool}
            user.Active = activeBool
            updated = true
        } else {
            return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Active must be boolean", active)
        }
    }

    if !updated {
        return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "No valid fields to update", nil)
    }

    return map[string]interface{}{
        "user": user,
        "changes": changes,
        "message": "User updated successfully",
    }, nil
}

func (h *UserHandler) listUsers(ctx context.Context, args map[string]interface{}) (interface{}, error) {
    page := int(getNumberDefault(args, "page", 1))
    limit := int(getNumberDefault(args, "limit", 10))
    activeOnly := getBooleanDefault(args, "active_only", false)
    search := getStringDefault(args, "search", "")

    // Validate pagination
    if page < 1 {
        page = 1
    }
    if limit < 1 || limit > 100 {
        limit = 10
    }

    // Filter users
    var filteredUsers []*User
    for _, user := range h.users {
        // Filter by active status
        if activeOnly && !user.Active {
            continue
        }

        // Filter by search term
        if search != "" {
            if !contains(user.Name, search) && !contains(user.Email, search) {
                continue
            }
        }

        filteredUsers = append(filteredUsers, user)
    }

    // Calculate pagination
    total := len(filteredUsers)
    totalPages := (total + limit - 1) / limit
    start := (page - 1) * limit
    end := start + limit

    if start >= total {
        filteredUsers = []*User{}
    } else {
        if end > total {
            end = total
        }
        filteredUsers = filteredUsers[start:end]
    }

    return map[string]interface{}{
        "users": filteredUsers,
        "pagination": map[string]interface{}{
            "page":        page,
            "limit":       limit,
            "total":       total,
            "total_pages": totalPages,
            "has_next":    page < totalPages,
            "has_prev":    page > 1,
        },
        "filters": map[string]interface{}{
            "active_only": activeOnly,
            "search":      search,
        },
    }, nil
}

// Helper functions
func getString(args map[string]interface{}, key string) (string, error) {
    value, exists := args[key]
    if !exists {
        return "", mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "Missing required parameter", key)
    }

    str, ok := value.(string)
    if !ok {
        return "", mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Parameter must be a string", key)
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

func getNumberDefault(args map[string]interface{}, key string, defaultValue float64) float64 {
    if value, exists := args[key]; exists {
        switch v := value.(type) {
        case float64:
            return v
        case int:
            return float64(v)
        case int64:
            return float64(v)
        }
    }
    return defaultValue
}

func getBooleanDefault(args map[string]interface{}, key string, defaultValue bool) bool {
    if value, exists := args[key]; exists {
        if b, ok := value.(bool); ok {
            return b
        }
    }
    return defaultValue
}

func isValidEmail(email string) bool {
    // Simple email validation for demo
    return len(email) > 3 && contains(email, "@") && contains(email, ".")
}

func contains(str, substr string) bool {
    return len(str) >= len(substr) && (str == substr ||
           (len(substr) > 0 && len(str) > len(substr) &&
            (str[:len(substr)] == substr ||
             str[len(str)-len(substr):] == substr ||
             findInString(str, substr))))
}

func findInString(str, substr string) bool {
    for i := 0; i <= len(str)-len(substr); i++ {
        if str[i:i+len(substr)] == substr {
            return true
        }
    }
    return false
}

func generateID() string {
    bytes := make([]byte, 8)
    rand.Read(bytes)
    return hex.EncodeToString(bytes)
}

func main() {
    // Create server with production settings
    s := server.NewServer("User Management MCP Server", "1.0.0",
        server.WithToolCapabilities(true),
        server.WithHost("0.0.0.0"),
        server.WithPort(8080),
    )

    // Register user management tool
    userTool := NewUserTool()
    userHandler := NewUserHandler()

    if err := s.RegisterTool(userTool, userHandler); err != nil {
        log.Fatalf("Failed to register user tool: %v", err)
    }

    fmt.Println("🚀 User Management MCP Server starting on :8080")
    fmt.Println()
    fmt.Println("Available operations:")
    fmt.Println("  • create_user - Create new users with validation")
    fmt.Println("  • get_user    - Retrieve users by ID or email")
    fmt.Println("  • update_user - Update user information")
    fmt.Println("  • list_users  - List users with pagination and search")
    fmt.Println()
    fmt.Println("Example usage:")
    fmt.Println(`  curl -X POST http://localhost:8080/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{
      "tool_name": "user_management",
      "operation_name": "create_user",
      "arguments": {
        "name": "John Doe",
        "email": "john@example.com",
        "send_welcome": true
      }
    }'`)

    if err := s.Start(":8080"); err != nil {
        log.Fatalf("Failed to start server: %v", err)
    }
}
```

### Testing Your Production Tool

```bash
# Create a user
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "user_management",
    "operation_name": "create_user",
    "arguments": {
      "name": "Alice Johnson",
      "email": "alice@example.com",
      "send_welcome": true
    }
  }'

# Get user by email
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "user_management",
    "operation_name": "get_user",
    "arguments": {
      "identifier": "alice@example.com",
      "type": "email"
    }
  }'

# List users with pagination
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "user_management",
    "operation_name": "list_users",
    "arguments": {
      "page": 1,
      "limit": 5,
      "active_only": true
    }
  }'
```

## 🎯 Production Deployment Checklist

### 1. Environment Configuration
- [ ] Set up environment variables for sensitive data
- [ ] Configure database connections
- [ ] Set up logging and monitoring
- [ ] Configure CORS and security headers

### 2. Error Handling
- [ ] Implement comprehensive error handling
- [ ] Add request validation
- [ ] Set up error logging and alerting
- [ ] Create user-friendly error messages

### 3. Performance
- [ ] Add connection pooling
- [ ] Implement caching where appropriate
- [ ] Set up rate limiting
- [ ] Configure timeouts

### 4. Security
- [ ] Add authentication and authorization
- [ ] Validate all inputs
- [ ] Use HTTPS in production
- [ ] Implement audit logging

### 5. Monitoring
- [ ] Set up health checks
- [ ] Add metrics collection
- [ ] Configure alerting
- [ ] Set up distributed tracing

## 🔗 What's Next?

Now that you have a solid foundation, explore these advanced topics:

1. **[Integration Patterns](INTEGRATION.md)** - Connect with existing systems
2. **[Deployment Guide](DEPLOYMENT.md)** - Deploy to production environments
3. **[API Documentation](API.md)** - Deep dive into the API
4. **[Examples](../examples/)** - More complex real-world examples

Happy coding with ProperMCP! 🚀
