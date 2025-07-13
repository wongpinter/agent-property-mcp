# Error Handling and Edge Case Examples

This example demonstrates comprehensive error handling patterns and edge case management in MCP applications.

## Overview

The error handling demo showcases various error scenarios that can occur in production MCP applications and demonstrates proper handling techniques:

1. **Timeout Scenarios** - Context timeouts and operation cancellation
2. **Validation Errors** - Parameter validation and type checking
3. **Resource Errors** - Network, database, and filesystem failures
4. **Concurrent Access** - Race conditions and thread safety
5. **Memory Pressure** - Resource exhaustion and OOM conditions
6. **Panic Recovery** - Graceful panic handling and recovery

## Running the Example

```bash
cd examples/errors
go run main.go
```

The server will start on `http://localhost:8085`

## Error Scenarios

### 1. Timeout Simulation

Tests timeout handling with configurable delays:

```bash
# Test successful operation (under 30s timeout)
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "error_demo",
    "operation_name": "timeout_simulation",
    "arguments": {
      "delay_seconds": 5,
      "operation_type": "fast"
    }
  }'

# Test timeout scenario (over 30s timeout)
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "error_demo",
    "operation_name": "timeout_simulation",
    "arguments": {
      "delay_seconds": 35,
      "operation_type": "slow"
    }
  }'
```

**Expected timeout error:**
```json
{
  "success": false,
  "error": {
    "code": "timeout",
    "message": "Operation timed out",
    "data": {
      "requested_delay": 35,
      "timeout_limit": 30,
      "operation_type": "slow"
    }
  }
}
```

### 2. Validation Errors

Tests parameter validation with various invalid inputs:

```bash
# Test invalid email format
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "error_demo",
    "operation_name": "validation_errors",
    "arguments": {
      "email": "invalid-email",
      "age": 25,
      "status": "active"
    }
  }'

# Test age out of range
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "error_demo",
    "operation_name": "validation_errors",
    "arguments": {
      "email": "user@example.com",
      "age": 200,
      "status": "active"
    }
  }'

# Test invalid status value
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "error_demo",
    "operation_name": "validation_errors",
    "arguments": {
      "email": "user@example.com",
      "age": 25,
      "status": "invalid_status"
    }
  }'
```

**Expected validation error:**
```json
{
  "success": false,
  "error": {
    "code": "invalid_parameter",
    "message": "Invalid email format",
    "data": {
      "parameter": "email",
      "value": "invalid-email",
      "expected": "valid email format (e.g., user@example.com)"
    }
  }
}
```

### 3. Resource Errors

Simulates various resource-related failures:

```bash
# Network connection error
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "error_demo",
    "operation_name": "resource_errors",
    "arguments": {
      "resource_type": "network",
      "error_type": "connection"
    }
  }'

# Database timeout error
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "error_demo",
    "operation_name": "resource_errors",
    "arguments": {
      "resource_type": "database",
      "error_type": "timeout"
    }
  }'

# Filesystem permission error
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "error_demo",
    "operation_name": "resource_errors",
    "arguments": {
      "resource_type": "filesystem",
      "error_type": "permission"
    }
  }'
```

### 4. Concurrent Access

Tests concurrent access patterns and race conditions:

```bash
# Safe concurrent access
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "error_demo",
    "operation_name": "concurrent_access",
    "arguments": {
      "concurrent_requests": 10,
      "simulate_race": false
    }
  }'

# Simulate race condition
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "error_demo",
    "operation_name": "concurrent_access",
    "arguments": {
      "concurrent_requests": 5,
      "simulate_race": true
    }
  }'
```

### 5. Memory Pressure

Tests memory allocation and out-of-memory scenarios:

```bash
# Normal memory allocation
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "error_demo",
    "operation_name": "memory_pressure",
    "arguments": {
      "memory_mb": 50,
      "cause_oom": false
    }
  }'

# Simulate out-of-memory
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "error_demo",
    "operation_name": "memory_pressure",
    "arguments": {
      "memory_mb": 1000,
      "cause_oom": true
    }
  }'
```

### 6. Panic Recovery

Demonstrates panic handling and recovery:

```bash
# Nil pointer panic (recovered)
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "error_demo",
    "operation_name": "panic_recovery",
    "arguments": {
      "panic_type": "nil_pointer",
      "should_recover": true
    }
  }'

# Index out of bounds panic
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "error_demo",
    "operation_name": "panic_recovery",
    "arguments": {
      "panic_type": "index_out_of_bounds",
      "should_recover": true
    }
  }'

# Type assertion panic
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{
    "tool_name": "error_demo",
    "operation_name": "panic_recovery",
    "arguments": {
      "panic_type": "type_assertion",
      "should_recover": true
    }
  }'
```

**Expected panic recovery response:**
```json
{
  "success": false,
  "error": {
    "code": "panic_recovered",
    "message": "Panic was recovered gracefully",
    "data": {
      "panic_type": "nil_pointer",
      "panic_value": "runtime error: invalid memory address or nil pointer dereference",
      "recovered": true
    }
  }
}
```

## Error Handling Patterns

### 1. Context-Aware Timeouts

```go
func (h *Handler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
    // Create timeout context
    timeoutCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()
    
    select {
    case result := <-doWork():
        return result, nil
    case <-timeoutCtx.Done():
        return nil, mcp.NewMCPError(mcp.ErrorCodeTimeout, "Operation timed out", nil)
    case <-ctx.Done():
        return nil, mcp.NewMCPError(mcp.ErrorCodeTimeout, "Request cancelled", nil)
    }
}
```

### 2. Comprehensive Parameter Validation

```go
func validateParameters(args map[string]interface{}) error {
    // Check required parameters
    email, err := getString(args, "email")
    if err != nil {
        return err
    }
    
    // Validate format
    if !isValidEmail(email) {
        return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid email format", map[string]interface{}{
            "parameter": "email",
            "value":     email,
            "expected":  "valid email format",
        })
    }
    
    return nil
}
```

### 3. Panic Recovery

```go
func (h *Handler) Handle(ctx context.Context, operation string, args map[string]interface{}) (result interface{}, err error) {
    defer func() {
        if r := recover(); r != nil {
            err = mcp.NewMCPError("panic_recovered", "Panic was recovered gracefully", map[string]interface{}{
                "panic_value": fmt.Sprintf("%v", r),
                "recovered":   true,
            })
        }
    }()
    
    // Your operation logic here
    return doOperation(args)
}
```

### 4. Resource Error Handling

```go
func handleResourceOperation() error {
    conn, err := connectToDatabase()
    if err != nil {
        return mcp.NewMCPError("database_connection_failed", "Failed to connect to database", map[string]interface{}{
            "host":  "localhost",
            "port":  5432,
            "error": err.Error(),
        })
    }
    defer conn.Close()
    
    // Use connection...
    return nil
}
```

## Best Practices

### Error Response Structure

Always provide detailed error information:

```go
return mcp.NewMCPError("error_code", "Human readable message", map[string]interface{}{
    "parameter":     "field_name",
    "received_type": "actual_type",
    "expected_type": "expected_type",
    "context":       "additional_context",
})
```

### Timeout Handling

- Always respect context cancellation
- Set reasonable timeout limits
- Provide clear timeout error messages
- Include timeout configuration in error details

### Validation Strategy

- Validate all required parameters first
- Check parameter types before values
- Provide specific validation error messages
- Include expected values in error responses

### Resource Management

- Always clean up resources (defer statements)
- Handle connection failures gracefully
- Provide retry mechanisms where appropriate
- Log resource errors for debugging

### Concurrent Safety

- Use proper synchronization primitives
- Avoid shared mutable state when possible
- Handle race conditions gracefully
- Test concurrent scenarios thoroughly

## Testing Error Scenarios

Use the provided examples to test your error handling:

```bash
# Run all error scenarios
./test_all_errors.sh

# Test specific error type
curl -X POST http://localhost:8085/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d @test_cases/timeout_error.json
```

This comprehensive error handling example demonstrates production-ready error management patterns for MCP applications.
