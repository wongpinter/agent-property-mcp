package unit

import (
	"testing"

	"repo.nusatek.id/sugeng/propermcp/pkg/mcp"
)

func TestParameterValidation(t *testing.T) {
	tests := []struct {
		name        string
		parameter   mcp.ToolParameter
		value       interface{}
		shouldError bool
		errorCode   string
	}{
		// String parameter tests
		{
			name:        "valid string parameter",
			parameter:   mcp.WithStringParameter("name", true, "User name"),
			value:       "John Doe",
			shouldError: false,
		},
		{
			name:        "invalid string parameter - wrong type",
			parameter:   mcp.WithStringParameter("name", true, "User name"),
			value:       123,
			shouldError: true,
			errorCode:   mcp.ErrorCodeInvalidParameter,
		},
		{
			name:        "missing required string parameter",
			parameter:   mcp.WithStringParameter("name", true, "User name"),
			value:       nil,
			shouldError: true,
			errorCode:   mcp.ErrorCodeMissingParameter,
		},
		{
			name:        "optional string parameter - missing",
			parameter:   mcp.WithStringParameter("nickname", false, "User nickname"),
			value:       nil,
			shouldError: false,
		},
		// Number parameter tests
		{
			name:        "valid number parameter - int",
			parameter:   mcp.WithNumberParameter("age", true, "User age"),
			value:       25,
			shouldError: false,
		},
		{
			name:        "valid number parameter - float",
			parameter:   mcp.WithNumberParameter("height", true, "User height"),
			value:       5.9,
			shouldError: false,
		},
		{
			name:        "invalid number parameter - string",
			parameter:   mcp.WithNumberParameter("age", true, "User age"),
			value:       "25",
			shouldError: true,
			errorCode:   mcp.ErrorCodeInvalidParameter,
		},
		// Boolean parameter tests
		{
			name:        "valid boolean parameter - true",
			parameter:   mcp.WithBooleanParameter("active", true, "Is active"),
			value:       true,
			shouldError: false,
		},
		{
			name:        "valid boolean parameter - false",
			parameter:   mcp.WithBooleanParameter("active", true, "Is active"),
			value:       false,
			shouldError: false,
		},
		{
			name:        "invalid boolean parameter - string",
			parameter:   mcp.WithBooleanParameter("active", true, "Is active"),
			value:       "true",
			shouldError: true,
			errorCode:   mcp.ErrorCodeInvalidParameter,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateParameter(tt.parameter, tt.value)
			
			if tt.shouldError {
				if err == nil {
					t.Errorf("Expected error but got none")
					return
				}
				
				if mcpErr, ok := err.(*mcp.MCPError); ok {
					if tt.errorCode != "" && mcpErr.Code != tt.errorCode {
						t.Errorf("Expected error code %s, got %s", tt.errorCode, mcpErr.Code)
					}
				} else {
					t.Errorf("Expected MCPError, got %T", err)
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
			}
		})
	}
}

// validateParameter is a simplified version of parameter validation
func validateParameter(param mcp.ToolParameter, value interface{}) error {
	// Check if parameter is required and value is missing
	if param.Required && value == nil {
		return mcp.NewMCPError(mcp.ErrorCodeMissingParameter, "Missing required parameter", param.Name)
	}
	
	// If value is nil and parameter is optional, it's valid
	if value == nil && !param.Required {
		return nil
	}
	
	// Validate based on parameter type
	switch param.Type {
	case "string":
		if _, ok := value.(string); !ok {
			return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Parameter must be a string", param.Name)
		}
	case "number":
		switch value.(type) {
		case int, int64, float64:
			// Valid number types
		default:
			return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Parameter must be a number", param.Name)
		}
	case "boolean":
		if _, ok := value.(bool); !ok {
			return mcp.NewMCPError(mcp.ErrorCodeInvalidParameter, "Parameter must be a boolean", param.Name)
		}
	}
	
	return nil
}

func TestMCPErrorCreation(t *testing.T) {
	tests := []struct {
		name    string
		code    string
		message string
		details string
	}{
		{
			name:    "simple error",
			code:    mcp.ErrorCodeInvalidParameter,
			message: "Invalid parameter",
			details: "test_param",
		},
		{
			name:    "timeout error",
			code:    mcp.ErrorCodeTimeout,
			message: "Operation timed out",
			details: "30s",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := mcp.NewMCPError(tt.code, tt.message, tt.details)
			
			if err.Code != tt.code {
				t.Errorf("Expected code %s, got %s", tt.code, err.Code)
			}
			
			if err.Message != tt.message {
				t.Errorf("Expected message %s, got %s", tt.message, err.Message)
			}
			
			if err.Details != tt.details {
				t.Errorf("Expected details %s, got %s", tt.details, err.Details)
			}
		})
	}
}

func TestParameterCreation(t *testing.T) {
	tests := []struct {
		name     string
		creator  func() mcp.ToolParameter
		expected mcp.ToolParameter
	}{
		{
			name: "string parameter",
			creator: func() mcp.ToolParameter {
				return mcp.WithStringParameter("name", true, "User name")
			},
			expected: mcp.ToolParameter{
				Name:        "name",
				Type:        "string",
				Description: "User name",
				Required:    true,
			},
		},
		{
			name: "number parameter",
			creator: func() mcp.ToolParameter {
				return mcp.WithNumberParameter("age", false, "User age")
			},
			expected: mcp.ToolParameter{
				Name:        "age",
				Type:        "number",
				Description: "User age",
				Required:    false,
			},
		},
		{
			name: "boolean parameter",
			creator: func() mcp.ToolParameter {
				return mcp.WithBooleanParameter("active", true, "Is active")
			},
			expected: mcp.ToolParameter{
				Name:        "active",
				Type:        "boolean",
				Description: "Is active",
				Required:    true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			param := tt.creator()
			
			if param.Name != tt.expected.Name {
				t.Errorf("Expected name %s, got %s", tt.expected.Name, param.Name)
			}
			
			if param.Type != tt.expected.Type {
				t.Errorf("Expected type %s, got %s", tt.expected.Type, param.Type)
			}
			
			if param.Description != tt.expected.Description {
				t.Errorf("Expected description %s, got %s", tt.expected.Description, param.Description)
			}
			
			if param.Required != tt.expected.Required {
				t.Errorf("Expected required %v, got %v", tt.expected.Required, param.Required)
			}
		})
	}
}
