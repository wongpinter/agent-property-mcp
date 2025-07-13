# Advanced MCP Workflow Examples

This directory contains advanced examples demonstrating sophisticated MCP patterns and integrations.

## Smart Tool Orchestration with Prompting

**File:** `smart_orchestration.go`  
**Port:** 8087

### Overview
Demonstrates intelligent tool orchestration where prompts are used to:
- Analyze data requirements for complex operations
- Automatically determine prerequisite tool calls
- Generate dynamic execution plans
- Orchestrate multiple tools based on context

### Key Features
- **Intelligent Data Analysis**: Uses prompts to determine what data is needed
- **Automatic Tool Orchestration**: Calls prerequisite tools automatically
- **Dynamic Planning**: Generates execution plans based on available vs required data
- **Context-Aware Decisions**: Makes smart decisions based on operation context

### Example Operations

#### Create User Report
```bash
curl -X POST http://localhost:8087/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "smart_orchestrator",
    "operation_name": "create_user_report",
    "arguments": {
      "user_id": "user123",
      "report_type": "comprehensive",
      "include_analytics": true
    }
  }'
```

#### Process Order
```bash
curl -X POST http://localhost:8087/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "smart_orchestrator",
    "operation_name": "process_order",
    "arguments": {
      "order_id": "order456",
      "force_process": false
    }
  }'
```

### Architecture
```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   MCP Client    │───▶│  Smart Tool      │───▶│  Data Check     │
│                 │    │  Orchestrator    │    │  Prompt         │
└─────────────────┘    └──────────────────┘    └─────────────────┘
                                │
                                ▼
                       ┌──────────────────┐
                       │  Orchestration   │
                       │  Plan Prompt     │
                       └──────────────────┘
                                │
                                ▼
                       ┌──────────────────┐
                       │  Prerequisite    │
                       │  Tool Calls      │
                       └──────────────────┘
```

### Use Cases
- **Complex Reporting**: Automatically gather data from multiple sources
- **Order Processing**: Check inventory, user status, and payment before processing
- **Smart Recommendations**: Analyze user behavior and generate personalized suggestions
- **Data Pipeline Orchestration**: Coordinate multiple data processing steps

## Service Layer Integration Pattern

**File:** `service_layer_integration.go`  
**Port:** 8088

### Overview
Demonstrates how to integrate MCP with existing business service layers by creating adapter patterns that:
- Preserve existing business logic
- Maintain clean separation of concerns
- Enable dependency injection for testability
- Provide MCP access to existing services

### Key Features
- **Adapter Pattern**: MCP handlers act as adapters to existing services
- **Dependency Injection**: Services are injected into handlers for testability
- **Business Logic Preservation**: Existing service logic remains unchanged
- **Clean Architecture**: Clear separation between MCP layer and business layer

### Architecture
```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   MCP Client    │───▶│  MCP Handler     │───▶│  Business       │
│                 │    │  (Adapter)       │    │  Service        │
└─────────────────┘    └──────────────────┘    └─────────────────┘
                                │                        │
                                │                        ▼
                                │               ┌─────────────────┐
                                │               │  Domain Model   │
                                │               │  (User, Order)  │
                                │               └─────────────────┘
                                │
                                ▼
                       ┌──────────────────┐
                       │  MCP Protocol    │
                       │  Translation     │
                       └──────────────────┘
```

### Example Operations

#### User Management
```bash
# Get user
curl -X POST http://localhost:8088/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "user_management",
    "operation_name": "get_user",
    "arguments": {"user_id": "user1"}
  }'

# Create user
curl -X POST http://localhost:8088/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "user_management",
    "operation_name": "create_user",
    "arguments": {
      "id": "user3",
      "name": "Bob Wilson",
      "email": "bob@example.com",
      "role": "customer"
    }
  }'

# List users
curl -X POST http://localhost:8088/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "user_management",
    "operation_name": "list_users",
    "arguments": {"limit": 5, "offset": 0}
  }'
```

#### Order Management
```bash
# Get order
curl -X POST http://localhost:8088/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "order_management",
    "operation_name": "get_order",
    "arguments": {"order_id": "order1"}
  }'

# Get user orders
curl -X POST http://localhost:8088/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "order_management",
    "operation_name": "get_user_orders",
    "arguments": {"user_id": "user1"}
  }'

# Update order status
curl -X POST http://localhost:8088/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "order_management",
    "operation_name": "update_order_status",
    "arguments": {
      "order_id": "order1",
      "status": "shipped"
    }
  }'
```

### Integration Benefits

1. **Minimal Code Changes**: Existing services require no modifications
2. **Testability**: Services can be mocked/stubbed for testing
3. **Maintainability**: Business logic remains in appropriate layers
4. **Scalability**: Easy to add new MCP tools for existing services
5. **Consistency**: Uniform MCP interface for diverse business operations

### Implementation Pattern

```go
// 1. Define your existing service interface
type UserService interface {
    GetUser(ctx context.Context, id string) (*User, error)
    CreateUser(ctx context.Context, user *User) error
    // ... other methods
}

// 2. Create MCP tool definition
type UserManagementTool struct {
    // Tool definition
}

// 3. Create adapter handler
type UserManagementHandler struct {
    userService UserService // Inject existing service
}

// 4. Implement MCP protocol translation
func (h *UserManagementHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    // Translate MCP call to service call
    // Handle errors and format responses
}
```

### Use Cases
- **Legacy System Integration**: Expose existing APIs through MCP
- **Microservice Orchestration**: Coordinate multiple services via MCP
- **API Gateway Pattern**: Unified MCP interface for diverse backends
- **Testing and Development**: Easy mocking and testing of business logic

## Running the Examples

### Prerequisites
```bash
cd /home/sugeng/Workspaces/go/wongpinter/propermcp
go mod tidy
```

### Build and Run
```bash
# Smart Orchestration
go run examples/workflows/smart_orchestration.go

# Service Layer Integration
go run examples/workflows/service_layer_integration.go
```

### Testing
```bash
# Test smart orchestration
curl http://localhost:8087/mcp/status
curl http://localhost:8087/mcp/tools
curl http://localhost:8087/mcp/prompts

# Test service integration
curl http://localhost:8088/mcp/status
curl http://localhost:8088/mcp/tools
```

## Best Practices

### Smart Orchestration
1. **Cache Data**: Avoid redundant tool calls by caching results
2. **Parallel Execution**: Execute independent operations in parallel
3. **Fallback Strategies**: Handle failed tool calls gracefully
4. **Context Preservation**: Maintain context across orchestrated calls

### Service Integration
1. **Interface Segregation**: Keep service interfaces focused and cohesive
2. **Error Translation**: Convert service errors to appropriate MCP errors
3. **Validation**: Validate inputs at the MCP layer before calling services
4. **Logging**: Log MCP operations for debugging and monitoring

These examples demonstrate advanced patterns that can be adapted to your specific use cases and existing architecture.
