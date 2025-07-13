package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
	"repo.nusatek.id/sugeng/propermcp/pkg/server"
)

// ErrorDemoTool demonstrates various error handling patterns
type ErrorDemoTool struct {
	name        string
	description string
	operations  []mcp.Operation
}

func NewErrorDemoTool() *ErrorDemoTool {
	return &ErrorDemoTool{
		name:        "error_demo",
		description: "Demonstrates comprehensive error handling patterns in ProperMCP",
		operations: []mcp.Operation{
			{
				Name:        "validate_user",
				Description: "Validate user data with comprehensive error handling",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("name", true, "User's full name"),
					mcp.WithStringParameter("email", true, "User's email address"),
					mcp.WithNumberParameter("age", false, "User's age (0-150)"),
					mcp.WithStringParameter("status", false, "User status", "active", "inactive", "pending"),
				},
			},
			{
				Name:        "simulate_error",
				Description: "Simulate different types of errors for testing",
				Parameters: []mcp.ToolParameter{
					mcp.WithStringParameter("error_type", true, "Type of error to simulate", "network", "database", "filesystem", "timeout"),
					mcp.WithStringParameter("subtype", false, "Error subtype"),
				},
			},
		},
	}
}

func (t *ErrorDemoTool) Name() string                { return t.name }
func (t *ErrorDemoTool) Description() string         { return t.description }
func (t *ErrorDemoTool) Operations() []mcp.Operation { return t.operations }

// ErrorDemoHandler handles error demonstration operations
type ErrorDemoHandler struct{}

func NewErrorDemoHandler() *ErrorDemoHandler {
	return &ErrorDemoHandler{}
}

func (h *ErrorDemoHandler) Handle(ctx context.Context, operation string, args map[string]interface{}) (interface{}, error) {
	switch operation {
	case "validate_user":
		return h.validateUser(ctx, args)
	case "simulate_error":
		return h.simulateError(ctx, args)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeOperationNotFound, "Unknown operation", operation)
	}
}

func (h *ErrorDemoHandler) validateUser(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	// Validate required parameters
	name, err := getString(args, "name")
	if err != nil {
		return nil, err
	}

	email, err := getString(args, "email")
	if err != nil {
		return nil, err
	}

	// Validate name length
	if len(name) < 2 || len(name) > 100 {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Name must be 2-100 characters", name)
	}

	// Validate email format (simple check)
	if !containsString(email, "@") || !containsString(email, ".") {
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid email format", email)
	}

	// Validate age if provided
	if _, exists := args["age"]; exists {
		age, err := getNumber(args, "age")
		if err != nil {
			return nil, err
		}
		if age < 0 || age > 150 {
			return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Age out of valid range", fmt.Sprintf("age=%v", age))
		}
	}

	// Validate status if provided
	if statusValue, exists := args["status"]; exists {
		status, ok := statusValue.(string)
		if !ok {
			return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Status must be a string", fmt.Sprintf("received: %T", statusValue))
		}

		validStatuses := []string{"active", "inactive", "pending"}
		if !contains(validStatuses, status) {
			return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Invalid status value", status)
		}
	}

	return map[string]interface{}{
		"valid":   true,
		"message": "User validation successful",
		"user": map[string]interface{}{
			"name":  name,
			"email": email,
		},
	}, nil
}

func (h *ErrorDemoHandler) simulateError(ctx context.Context, args map[string]interface{}) (interface{}, error) {
	errorType, err := getString(args, "error_type")
	if err != nil {
		return nil, err
	}

	subtype := getStringDefault(args, "subtype", "default")

	switch errorType {
	case "network":
		return h.simulateNetworkError(subtype)
	case "database":
		return h.simulateDatabaseError(subtype)
	case "filesystem":
		return h.simulateFilesystemError(subtype)
	case "timeout":
		return h.simulateTimeoutError(subtype)
	default:
		return nil, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Unknown error type", errorType)
	}
}

func (h *ErrorDemoHandler) simulateNetworkError(errorType string) (interface{}, error) {
	switch errorType {
	case "connection":
		return nil, mcp.NewMCPError("network_connection_failed", "Failed to connect to remote server", "api.example.com:443")
	case "timeout":
		return nil, mcp.NewMCPError("network_timeout", "Network request timed out", "https://api.example.com/data")
	case "not_found":
		return nil, mcp.NewMCPError("resource_not_found", "Remote resource not found", "https://api.example.com/users/123")
	case "permission":
		return nil, mcp.NewMCPError("access_denied", "Insufficient permissions to access resource", "admin_access required")
	default:
		return map[string]interface{}{
			"message": "Network operation completed",
			"type":    errorType,
		}, nil
	}
}

func (h *ErrorDemoHandler) simulateDatabaseError(errorType string) (interface{}, error) {
	switch errorType {
	case "connection":
		return nil, mcp.NewMCPError("database_connection_failed", "Failed to connect to database", "localhost:5432")
	case "timeout":
		return nil, mcp.NewMCPError("database_timeout", "Database query timed out", "SELECT * FROM large_table")
	case "not_found":
		return nil, mcp.NewMCPError("record_not_found", "Database record not found", "users.id=123")
	case "permission":
		return nil, mcp.NewMCPError("database_access_denied", "Insufficient database permissions", "DELETE privilege required")
	default:
		return map[string]interface{}{
			"message": "Database operation completed",
			"type":    errorType,
		}, nil
	}
}

func (h *ErrorDemoHandler) simulateFilesystemError(errorType string) (interface{}, error) {
	switch errorType {
	case "not_found":
		return nil, mcp.NewMCPError("file_not_found", "File or directory not found", "/path/to/nonexistent/file.txt")
	case "permission":
		return nil, mcp.NewMCPError("permission_denied", "Permission denied accessing file", "/etc/shadow")
	case "connection":
		return nil, mcp.NewMCPError("filesystem_unavailable", "Filesystem temporarily unavailable", "/mnt/network_drive")
	default:
		return map[string]interface{}{
			"message": "Filesystem operation completed",
			"type":    errorType,
		}, nil
	}
}

func (h *ErrorDemoHandler) simulateTimeoutError(errorType string) (interface{}, error) {
	switch errorType {
	case "short":
		time.Sleep(100 * time.Millisecond)
		return nil, mcp.NewMCPError(mcp.ErrorCodeTimeout, "Operation timed out", "100ms delay")
	case "long":
		time.Sleep(1 * time.Second)
		return nil, mcp.NewMCPError(mcp.ErrorCodeTimeout, "Operation timed out", "1s delay")
	default:
		return map[string]interface{}{
			"message": "Timeout operation completed",
			"type":    errorType,
		}, nil
	}
}

// Helper functions
func getString(args map[string]interface{}, key string) (string, error) {
	value, exists := args[key]
	if !exists {
		return "", mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "Missing required parameter", key)
	}

	str, ok := value.(string)
	if !ok {
		return "", mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Parameter must be a string", fmt.Sprintf("%s: %T", key, value))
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

func getNumber(args map[string]interface{}, key string) (float64, error) {
	value, exists := args[key]
	if !exists {
		return 0, mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "Missing required parameter", key)
	}

	switch v := value.(type) {
	case float64:
		return v, nil
	case int:
		return float64(v), nil
	case int64:
		return float64(v), nil
	default:
		return 0, mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Parameter must be a number", fmt.Sprintf("%s: %T", key, value))
	}
}

func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

func containsString(str, substr string) bool {
	return len(str) >= len(substr) && findInString(str, substr)
}

func findInString(str, substr string) bool {
	for i := 0; i <= len(str)-len(substr); i++ {
		if str[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func main() {
	// Create server
	s := server.NewServer("Error Demo MCP Server", "1.0.0",
		server.WithToolCapabilities(true),
		server.WithHost("localhost"),
		server.WithPort(8080),
	)

	// Register error demo tool
	errorTool := NewErrorDemoTool()
	errorHandler := NewErrorDemoHandler()

	if err := s.RegisterTool(errorTool, errorHandler); err != nil {
		log.Fatalf("Failed to register error demo tool: %v", err)
	}

	fmt.Println("🚨 Error Demo MCP Server starting on :8080")
	fmt.Println()
	fmt.Println("Available operations:")
	fmt.Println("  • validate_user - Comprehensive user validation with error handling")
	fmt.Println("  • simulate_error - Simulate various error conditions for testing")
	fmt.Println()
	fmt.Println("Example usage:")
	fmt.Println(`  curl -X POST http://localhost:8080/mcp/tools/invoke \
    -H "Content-Type: application/json" \
    -d '{
      "tool_name": "error_demo",
      "operation_name": "validate_user",
      "arguments": {
        "name": "John Doe",
        "email": "john@example.com",
        "age": 30,
        "status": "active"
      }
    }'`)

	if err := s.Start(":8080"); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
