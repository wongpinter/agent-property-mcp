# Calculator Tool Example

This example demonstrates a comprehensive calculator tool implementation using the ProperMCP framework.

## Features

The calculator tool provides the following operations:

### 1. Arithmetic Operations
- **add**: Addition of two numbers
- **subtract**: Subtraction of two numbers
- **multiply**: Multiplication of two numbers
- **divide**: Division of two numbers (with zero-division protection)

### 2. Power Operations
- **power**: Calculate x^y

### 3. Square Root
- **sqrt**: Calculate square root (with negative number protection)

### 4. Trigonometric Functions
- **sin**: Sine function
- **cos**: Cosine function
- **tan**: Tangent function
- **asin**: Arcsine function (with domain validation)
- **acos**: Arccosine function (with domain validation)
- **atan**: Arctangent function

### 5. Logarithmic Functions
- **logarithm**: Natural logarithm or logarithm with custom base

## Running the Example

```bash
cd examples/calculator
go run main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Get Server Status
```bash
curl http://localhost:8080/mcp/status
```

### List Available Tools
```bash
curl http://localhost:8080/mcp/tools
```

### Example Requests

#### Basic Arithmetic
```bash
# Addition
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{"tool_name":"calculator","operation_name":"arithmetic","arguments":{"operation":"add","x":10,"y":5}}'

# Division
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{"tool_name":"calculator","operation_name":"arithmetic","arguments":{"operation":"divide","x":20,"y":4}}'
```

#### Power Operations
```bash
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{"tool_name":"calculator","operation_name":"power","arguments":{"base":2,"exponent":8}}'
```

#### Square Root
```bash
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{"tool_name":"calculator","operation_name":"sqrt","arguments":{"number":16}}'
```

#### Trigonometry
```bash
# Sine of π/2 (90 degrees)
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{"tool_name":"calculator","operation_name":"trigonometry","arguments":{"function":"sin","angle":1.5708}}'
```

#### Logarithm
```bash
# Natural logarithm
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{"tool_name":"calculator","operation_name":"logarithm","arguments":{"number":2.718}}'

# Base-10 logarithm
curl -X POST http://localhost:8080/mcp/tools/invoke \
  -H "Content-Type: application/json" \
  -d '{"tool_name":"calculator","operation_name":"logarithm","arguments":{"number":100,"base":10}}'
```

## Error Handling

The calculator includes comprehensive error handling:

- **Division by zero**: Returns error with code "division_by_zero"
- **Invalid domain**: For functions like sqrt of negative numbers
- **Overflow**: For results that are infinite
- **Invalid input**: For out-of-range values in trigonometric functions
- **Parameter validation**: Ensures all required parameters are provided and valid

## Response Format

### Success Response
```json
{
  "status": "success",
  "result": 15
}
```

### Error Response
```json
{
  "status": "error",
  "error_code": "division_by_zero",
  "message": "cannot divide by zero"
}
```

## Implementation Details

- **Type Safety**: Handles multiple number formats (int, float64, string)
- **Validation**: Comprehensive parameter validation
- **Error Codes**: Machine-readable error codes for different error types
- **Context Support**: All operations support context cancellation
- **Thread Safety**: Safe for concurrent use

This example demonstrates best practices for:
- Tool interface implementation
- Parameter validation
- Error handling
- Type conversion
- Mathematical operations with proper bounds checking
